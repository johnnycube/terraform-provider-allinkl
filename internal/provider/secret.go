// Copyright (c) 2026 Johannes Küber
// SPDX-License-Identifier: MPL-2.0
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, You can obtain one at https://mozilla.org/MPL/2.0/.

package provider

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
)

// secret describes a credential argument in its two forms: `<name>`, which
// the plan and state carry, and the write-only `<name>_wo`, which reaches KAS
// but never the state. `<name>_wo_version` triggers sending `<name>_wo` again,
// because a changed write-only value alone does not show in a plan.
type secret struct {
	name string // attribute name, e.g. "password"
	what string // what the value is, for descriptions and errors, e.g. "FTP password"
	// required makes one of the two forms mandatory on create. Import needs
	// neither: KAS keeps the credential it has.
	required bool
}

func (s secret) wo() string      { return s.name + "_wo" }
func (s secret) version() string { return s.name + "_wo_version" }

// attributes returns the three schema attributes. desc says what the value
// is; validators apply to both forms.
func (s secret) attributes(desc string, validators ...validator.String) map[string]schema.Attribute {
	legacy := append([]validator.String{stringvalidator.ConflictsWith(path.MatchRoot(s.wo()))}, validators...)
	need := ""
	if s.required {
		need = " Creating the resource needs `" + s.wo() + "` or `" + s.name + "`; an import needs neither, " +
			"and without one KAS keeps the value it has."
	}
	return map[string]schema.Attribute{
		s.name: schema.StringAttribute{
			Optional:  true,
			Sensitive: true,
			MarkdownDescription: desc + " Stored in the plan and state; works with any Terraform or OpenTofu " +
				"version, prefer `" + s.wo() + "` where available. Not read back from KAS, so drift is not " +
				"detectable; changing the value sends it. Conflicts with `" + s.wo() + "`.",
			Validators: legacy,
		},
		s.wo(): schema.StringAttribute{
			Optional:  true,
			Sensitive: true,
			WriteOnly: true,
			MarkdownDescription: desc + " Write-only: sent to KAS and never stored in the plan or state, so it " +
				"can come from an ephemeral resource. Sent on create and whenever `" + s.version() + "` changes; " +
				"a changed value alone is not detected. Requires Terraform 1.11 or OpenTofu 1.11." + need,
			Validators: validators,
		},
		s.version(): schema.Int64Attribute{
			Optional: true,
			MarkdownDescription: "Any number; changing it sends `" + s.wo() + "` to KAS again. Bump it to " +
				"rotate the value.",
			Validators: []validator.Int64{int64validator.AlsoRequires(path.MatchRoot(s.wo()))},
		},
	}
}

// requireOnCreate reports a create whose configuration sets neither form.
// The check lives in ModifyPlan rather than in a config validator because
// an imported object may go without the credential.
func (s secret) requireOnCreate(ctx context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse) {
	if !s.required || req.Plan.Raw.IsNull() || !req.State.Raw.IsNull() {
		return
	}
	var legacy, wo types.String
	resp.Diagnostics.Append(req.Config.GetAttribute(ctx, path.Root(s.name), &legacy)...)
	resp.Diagnostics.Append(req.Config.GetAttribute(ctx, path.Root(s.wo()), &wo)...)
	if resp.Diagnostics.HasError() || !legacy.IsNull() || !wo.IsNull() {
		return
	}
	resp.Diagnostics.AddAttributeError(path.Root(s.wo()), "Missing "+s.what,
		fmt.Sprintf("Creating the resource needs %s or %s. To manage an existing object without it, import it.",
			s.wo(), s.name))
}

// value returns the configured credential: the stored form when set, else
// the write-only form from the configuration, which the plan never carries.
// Both unset yields "".
func (s secret) value(ctx context.Context, legacy types.String, config tfsdk.Config, diags *diag.Diagnostics) string {
	if !legacy.IsNull() {
		return legacy.ValueString()
	}
	var wo types.String
	diags.Append(config.GetAttribute(ctx, path.Root(s.wo()), &wo)...)
	return wo.ValueString()
}

// changed reports whether an update must send the credential, and which
// value. A removed stored form leaves the credential at KAS as it is.
func (s secret) changed(ctx context.Context, plan, state types.String, planVer, stateVer types.Int64, config tfsdk.Config, diags *diag.Diagnostics) (string, bool) {
	if !plan.IsNull() && !plan.Equal(state) {
		return plan.ValueString(), true
	}
	if planVer.IsNull() || planVer.Equal(stateVer) {
		return "", false
	}
	var wo types.String
	diags.Append(config.GetAttribute(ctx, path.Root(s.wo()), &wo)...)
	if !diags.HasError() && wo.ValueString() == "" {
		diags.AddAttributeError(path.Root(s.wo()), "Missing "+s.what,
			s.version()+" changed but "+s.wo()+" is not set.")
		return "", false
	}
	return wo.ValueString(), true
}

// passThroughUpgrader moves state from an older schema version whose JSON
// encoding the current schema reads unchanged — a list of strings becomes a
// set of strings this way.
func passThroughUpgrader(_ context.Context, req resource.UpgradeStateRequest, resp *resource.UpgradeStateResponse) {
	raw, ok := rawState(req, resp)
	if !ok {
		return
	}
	writeState(raw, resp)
}

// rawState decodes the prior state as a JSON object.
func rawState(req resource.UpgradeStateRequest, resp *resource.UpgradeStateResponse) (map[string]json.RawMessage, bool) {
	if req.RawState == nil {
		resp.Diagnostics.AddError("Missing prior state", "The resource has no state to upgrade.")
		return nil, false
	}
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(req.RawState.JSON, &raw); err != nil {
		resp.Diagnostics.AddError("Unreadable prior state", "The resource state is not a JSON object.")
		return nil, false
	}
	return raw, true
}

// writeState encodes raw as the upgraded state.
func writeState(raw map[string]json.RawMessage, resp *resource.UpgradeStateResponse) {
	out, err := json.Marshal(raw)
	if err != nil {
		resp.Diagnostics.AddError("Failed to upgrade state", err.Error())
		return
	}
	resp.DynamicValue = &tfprotov6.DynamicValue{JSON: out}
}
