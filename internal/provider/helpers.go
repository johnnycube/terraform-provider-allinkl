// Copyright (c) 2026 Johannes Küber
// SPDX-License-Identifier: MPL-2.0
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, You can obtain one at https://mozilla.org/MPL/2.0/.

package provider

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

// stringsToList converts a Go slice into a types.List of strings; an empty or
// nil slice yields a null list so it round-trips with optional attributes.
func stringsToList(ctx context.Context, in []string, diags *diag.Diagnostics) types.List {
	if len(in) == 0 {
		return types.ListNull(types.StringType)
	}
	l, d := types.ListValueFrom(ctx, types.StringType, in)
	diags.Append(d...)
	return l
}

// setToStrings converts a types.Set of strings into a Go slice; null and
// unknown sets yield nil.
func setToStrings(ctx context.Context, s types.Set, diags *diag.Diagnostics) []string {
	if s.IsNull() || s.IsUnknown() {
		return nil
	}
	var out []string
	diags.Append(s.ElementsAs(ctx, &out, false)...)
	return out
}

// stringsToSet converts a Go slice into a types.Set of strings; an empty or
// nil slice yields a null set.
func stringsToSet(ctx context.Context, in []string, diags *diag.Diagnostics) types.Set {
	if len(in) == 0 {
		return types.SetNull(types.StringType)
	}
	s, d := types.SetValueFrom(ctx, types.StringType, in)
	diags.Append(d...)
	return s
}

// refreshSet returns the set KAS reports for an optional attribute whose
// previous value is prev. An unset attribute stays null while KAS reports
// nothing; a configured empty set stays empty, so `[]` and an absent
// argument both round-trip without a diff.
func refreshSet(ctx context.Context, prev types.Set, in []string, diags *diag.Diagnostics) types.Set {
	if len(in) == 0 {
		if prev.IsNull() {
			return prev
		}
		return types.SetValueMust(types.StringType, []attr.Value{})
	}
	return stringsToSet(ctx, in, diags)
}

// saveCreated records an object in the state right after KAS created it, before
// the follow-up calls of Create run. Should one of those calls fail, Terraform
// keeps the object as tainted and replaces it on the next apply — without this
// it would exist at KAS but not in the state, and the next apply would create
// a second one. Computed values not known yet are stored as null, because a
// state cannot hold unknown values.
func saveCreated(ctx context.Context, state *tfsdk.State, model any) diag.Diagnostics {
	diags := state.Set(ctx, model)
	if diags.HasError() {
		return diags
	}
	raw, err := tftypes.Transform(state.Raw, unknownAsNull)
	if err != nil {
		diags.AddError("Failed to record the created object in the state", err.Error())
		return diags
	}
	state.Raw = raw
	return diags
}

// unknownAsNull is a tftypes.Transform callback that replaces unknown values
// with null values of the same type.
func unknownAsNull(_ *tftypes.AttributePath, v tftypes.Value) (tftypes.Value, error) {
	if !v.IsKnown() {
		return tftypes.NewValue(v.Type(), nil), nil
	}
	return v, nil
}
