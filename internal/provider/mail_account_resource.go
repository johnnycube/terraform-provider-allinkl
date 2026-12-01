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
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/setvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"
	"github.com/hashicorp/terraform-plugin-log/tflog"

	"github.com/johnnycube/kasapi"
)

var (
	_ resource.Resource                 = (*mailAccountResource)(nil)
	_ resource.ResourceWithConfigure    = (*mailAccountResource)(nil)
	_ resource.ResourceWithImportState  = (*mailAccountResource)(nil)
	_ resource.ResourceWithModifyPlan   = (*mailAccountResource)(nil)
	_ resource.ResourceWithUpgradeState = (*mailAccountResource)(nil)
)

func NewMailAccountResource() resource.Resource {
	return &mailAccountResource{}
}

type mailAccountResource struct {
	client *kasapi.Client
}

type mailAccountModel struct {
	ID               types.String `tfsdk:"id"`
	LocalPart        types.String `tfsdk:"local_part"`
	Domain           types.String `tfsdk:"domain"`
	Password         types.String `tfsdk:"password"`
	PasswordWO       types.String `tfsdk:"password_wo"`
	PasswordWOVer    types.Int64  `tfsdk:"password_wo_version"`
	CopyAddresses    types.Set    `tfsdk:"copy_addresses"`
	SenderAliases    types.Set    `tfsdk:"sender_aliases"`
	Address          types.String `tfsdk:"address"`
	State            types.String `tfsdk:"state"`
	AllowedClients   types.Set    `tfsdk:"allowed_clients"`
	WebmailAutologin types.Bool   `tfsdk:"webmail_autologin"`
	Responder        types.Object `tfsdk:"responder"`
	Filters          types.Set    `tfsdk:"filters"`
	SpamFilters      types.List   `tfsdk:"spam_filters"`
}

// responderModel is the `responder` block. Its presence turns the
// autoresponder on.
type responderModel struct {
	Text        types.String `tfsdk:"text"`
	ContentType types.String `tfsdk:"content_type"`
	DisplayName types.String `tfsdk:"display_name"`
	Start       types.String `tfsdk:"start"`
	End         types.String `tfsdk:"end"`
}

var responderAttrTypes = map[string]attr.Type{
	"text": types.StringType, "content_type": types.StringType, "display_name": types.StringType,
	"start": types.StringType, "end": types.StringType,
}

var mailStates = map[string]kasapi.MailState{
	"active":           kasapi.MailActive,
	"receive_disabled": kasapi.MailReceiveDisabled,
	"forbidden":        kasapi.MailForbidden,
}

func mailStateName(s kasapi.MailState) string {
	for name, v := range mailStates {
		if v == s {
			return name
		}
	}
	return string(s)
}

// responderFromObject converts the block into the kasapi responder; a null
// object is an inactive responder.
func responderFromObject(ctx context.Context, obj types.Object, diags *diag.Diagnostics) kasapi.Responder {
	if obj.IsNull() || obj.IsUnknown() {
		return kasapi.Responder{}
	}
	var m responderModel
	diags.Append(obj.As(ctx, &m, basetypes.ObjectAsOptions{})...)
	r := kasapi.Responder{Active: true, Text: m.Text.ValueString(), ContentType: m.ContentType.ValueString(), DisplayName: m.DisplayName.ValueString()}
	for _, f := range []struct {
		v   types.String
		dst *time.Time
		key string
	}{{m.Start, &r.Start, "start"}, {m.End, &r.End, "end"}} {
		if f.v.IsNull() || f.v.ValueString() == "" {
			continue
		}
		t, err := time.Parse(time.RFC3339, f.v.ValueString())
		if err != nil {
			diags.AddAttributeError(path.Root("responder").AtName(f.key), "Invalid timestamp", err.Error())
			continue
		}
		*f.dst = t
	}
	return r
}

// responderObject converts the responder KAS reports into the block; an
// inactive responder is a null object. Timestamps keep the configured
// spelling when they denote the same instant.
func responderObject(ctx context.Context, r kasapi.Responder, prev types.Object, diags *diag.Diagnostics) types.Object {
	if !r.Active {
		return types.ObjectNull(responderAttrTypes)
	}
	m := responderModel{
		Text: types.StringValue(r.Text), ContentType: types.StringValue(r.ContentType),
		DisplayName: types.StringValue(r.DisplayName), Start: types.StringNull(), End: types.StringNull(),
	}
	if r.ContentType == "" {
		m.ContentType = types.StringValue("text")
	}
	var old responderModel
	if !prev.IsNull() && !prev.IsUnknown() {
		diags.Append(prev.As(ctx, &old, basetypes.ObjectAsOptions{})...)
	}
	keep := func(configured types.String, t time.Time) types.String {
		if t.IsZero() {
			return types.StringNull()
		}
		if c, err := time.Parse(time.RFC3339, configured.ValueString()); err == nil && c.Equal(t) {
			return configured
		}
		return types.StringValue(t.UTC().Format(time.RFC3339))
	}
	m.Start, m.End = keep(old.Start, r.Start), keep(old.End, r.End)
	if old.DisplayName.IsNull() && r.DisplayName == "" {
		m.DisplayName = types.StringNull()
	}
	obj, d := types.ObjectValueFrom(ctx, responderAttrTypes, m)
	diags.Append(d...)
	return obj
}

// mailFilterModel is one entry of `filters`.
type mailFilterModel struct {
	Name   types.String `tfsdk:"name"`
	Action types.String `tfsdk:"action"`
	Target types.String `tfsdk:"target"`
}

var mailFilterAttrTypes = map[string]attr.Type{
	"name": types.StringType, "action": types.StringType, "target": types.StringType,
}

// mailFilterActions lists the actions of content filters; the ones with
// true take a target.
var mailFilterActions = map[string]bool{"delete": false, "mark": false, "move": true, "forward": true}

// filtersFrom converts the `filters` set into kasapi filters. KAS spells an
// action with its target as `move=<folder>` or `forward=<address>`.
func filtersFrom(ctx context.Context, set types.Set, diags *diag.Diagnostics) []kasapi.MailFilter {
	if set.IsNull() || set.IsUnknown() {
		return nil
	}
	var entries []mailFilterModel
	diags.Append(set.ElementsAs(ctx, &entries, false)...)
	out := make([]kasapi.MailFilter, 0, len(entries))
	for _, e := range entries {
		action := e.Action.ValueString()
		if t := e.Target.ValueString(); t != "" {
			action += "=" + t
		}
		out = append(out, kasapi.MailFilter{Name: e.Name.ValueString(), Action: action})
	}
	return out
}

// mailFilterValidator checks that `target` comes with the actions that take
// one, and only with them.
type mailFilterValidator struct{}

func (mailFilterValidator) Description(context.Context) string {
	return "`target` is set for the actions `move` and `forward`, and only for them"
}

func (v mailFilterValidator) MarkdownDescription(ctx context.Context) string {
	return v.Description(ctx)
}

func (mailFilterValidator) ValidateObject(_ context.Context, req validator.ObjectRequest, resp *validator.ObjectResponse) {
	if req.ConfigValue.IsNull() || req.ConfigValue.IsUnknown() {
		return
	}
	attrs := req.ConfigValue.Attributes()
	action, _ := attrs["action"].(types.String)
	target, _ := attrs["target"].(types.String)
	if action.IsUnknown() || target.IsUnknown() {
		return
	}
	needs := mailFilterActions[action.ValueString()]
	switch {
	case needs && target.IsNull():
		resp.Diagnostics.AddAttributeError(req.Path.AtName("target"), "Missing filter target",
			fmt.Sprintf("The action %q needs a target: a folder for move, an address for forward.", action.ValueString()))
	case !needs && !target.IsNull():
		resp.Diagnostics.AddAttributeError(req.Path.AtName("target"), "Unexpected filter target",
			"Only the actions move and forward take a target.")
	}
}

func (r *mailAccountResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_mail_account"
}

func (r *mailAccountResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Manages a mailbox hosted at all-inkl.com (KAS).",
		Version:             2,
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "KAS-assigned mail login, e.g. `m1234567`.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"local_part": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "Part of the address before the `@`. Changing it forces a new mailbox.",
				Validators: []validator.String{
					stringvalidator.LengthAtLeast(1),
				},
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"domain": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "Domain part of the address. Must be hosted in the KAS account. Changing it forces a new mailbox.",
				Validators: []validator.String{
					stringvalidator.LengthAtLeast(3),
				},
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"password": schema.StringAttribute{
				Optional:  true,
				Sensitive: true,
				MarkdownDescription: "Mailbox password, stored in the plan and state. Works with any Terraform " +
					"or OpenTofu version; prefer `password_wo` where available. KAS never returns passwords, so " +
					"drift is not detectable; changing the value updates it. Conflicts with `password_wo`.",
				Validators: []validator.String{
					stringvalidator.LengthAtLeast(8),
					stringvalidator.ConflictsWith(path.MatchRoot("password_wo")),
				},
			},
			"password_wo": schema.StringAttribute{
				Optional:  true,
				Sensitive: true,
				WriteOnly: true,
				MarkdownDescription: "Mailbox password, write-only: it is sent to KAS and never stored in the " +
					"plan or state, so it can come from an ephemeral resource. Used on create and whenever " +
					"`password_wo_version` changes; a changed value alone is not detected. Requires " +
					"Terraform 1.11 or OpenTofu 1.11.",
				Validators: []validator.String{
					stringvalidator.LengthAtLeast(8),
				},
			},
			"password_wo_version": schema.Int64Attribute{
				Optional: true,
				MarkdownDescription: "Any number; changing it sends `password_wo` to KAS again. Bump it to " +
					"rotate the password.",
				Validators: []validator.Int64{
					int64validator.AlsoRequires(path.MatchRoot("password_wo")),
				},
			},
			"copy_addresses": schema.SetAttribute{
				Optional:            true,
				ElementType:         types.StringType,
				MarkdownDescription: "Addresses that receive a copy of every incoming mail.",
				Validators: []validator.Set{
					setvalidator.SizeAtMost(10),
					setvalidator.ValueStringsAre(stringvalidator.LengthAtLeast(3)),
				},
			},
			"sender_aliases": schema.SetAttribute{
				Optional:    true,
				ElementType: types.StringType,
				MarkdownDescription: "Addresses the mailbox may use in the FROM header when sending. " +
					"Aliases only affect sending; to receive mail under an alias, create an " +
					"`allinkl_mail_forward` pointing at this mailbox instead.",
				Validators: []validator.Set{
					setvalidator.ValueStringsAre(stringvalidator.LengthAtLeast(3)),
				},
			},
			"address": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Full primary address (`local_part@domain`).",
			},
			"state": schema.StringAttribute{
				Optional: true,
				Computed: true,
				Default:  stringdefault.StaticString("active"),
				MarkdownDescription: "`active` (default), `receive_disabled` (rejects new mail, stored mail stays " +
					"retrievable) or `forbidden` (rejects mail and blocks retrieval).",
				Validators: []validator.String{stringvalidator.OneOf("active", "receive_disabled", "forbidden")},
			},
			"allowed_clients": schema.SetAttribute{
				Optional:            true,
				ElementType:         types.StringType,
				MarkdownDescription: "Clients allowed to access the mailbox: IP addresses, CIDR networks or `webmail`. Unset means unrestricted.",
				Validators:          []validator.Set{setvalidator.ValueStringsAre(stringvalidator.LengthAtLeast(1))},
			},
			"webmail_autologin": schema.BoolAttribute{
				Optional:            true,
				Computed:            true,
				Default:             booldefault.StaticBool(true),
				MarkdownDescription: "Whether the KAS panel may open webmail without the mailbox password.",
			},
			"responder": schema.SingleNestedAttribute{
				Optional:            true,
				MarkdownDescription: "Autoresponder. Present turns it on; absent turns it off.",
				Attributes: map[string]schema.Attribute{
					"text": schema.StringAttribute{
						Required:            true,
						MarkdownDescription: "Reply text.",
						Validators:          []validator.String{stringvalidator.LengthAtLeast(1)},
					},
					"content_type": schema.StringAttribute{
						Optional:            true,
						Computed:            true,
						Default:             stringdefault.StaticString("text"),
						MarkdownDescription: "`text` (default) or `html`.",
						Validators:          []validator.String{stringvalidator.OneOf("text", "html")},
					},
					"display_name": schema.StringAttribute{
						Optional:            true,
						MarkdownDescription: "Sender name shown on the reply.",
					},
					"start": schema.StringAttribute{
						Optional:            true,
						MarkdownDescription: "Start of the responder window, RFC 3339. Set `start` and `end` together.",
					},
					"end": schema.StringAttribute{
						Optional:            true,
						MarkdownDescription: "End of the responder window, RFC 3339.",
					},
				},
			},
			"filters": schema.SetNestedAttribute{
				Optional: true,
				MarkdownDescription: "Standard filters of the mailbox; `allinkl_mail_filters` lists the names. " +
					"Not read back from KAS: KAS reports active filters under other names, see `spam_filters`, " +
					"so a change at KAS is not detected.",
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"name": schema.StringAttribute{
							Required:            true,
							MarkdownDescription: "Filter name as `allinkl_mail_filters` lists it.",
							Validators: []validator.String{
								stringvalidator.LengthAtLeast(1),
								stringvalidator.RegexMatches(regexp.MustCompile(`^[^;:]+$`), "must not contain `;` or `:`"),
							},
						},
						"action": schema.StringAttribute{
							Optional: true,
							MarkdownDescription: "What a content filter does with a match: `delete`, `mark`, `move` " +
								"(into the folder `target`) or `forward` (to the address `target`). Other filters take none.",
							Validators: []validator.String{stringvalidator.OneOf("delete", "mark", "move", "forward")},
						},
						"target": schema.StringAttribute{
							Optional:            true,
							MarkdownDescription: "Folder for `move`, address for `forward`.",
							Validators: []validator.String{
								stringvalidator.LengthAtLeast(1),
								stringvalidator.RegexMatches(regexp.MustCompile(`^[^;]+$`), "must not contain `;`"),
							},
						},
					},
					Validators: []validator.Object{mailFilterValidator{}},
				},
			},
			"spam_filters": schema.ListAttribute{
				Computed:            true,
				ElementType:         types.StringType,
				MarkdownDescription: "Filters active on the mailbox, as KAS names them.",
			},
		},
	}
}

func (r *mailAccountResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}
	client, ok := req.ProviderData.(*kasapi.Client)
	if !ok {
		resp.Diagnostics.AddError("Unexpected resource configure type",
			fmt.Sprintf("Expected *kasapi.Client, got: %T", req.ProviderData))
		return
	}
	r.client = client
}

// ModifyPlan requires a password on create and keeps spam_filters known
// when the filters do not change.
func (r *mailAccountResource) ModifyPlan(ctx context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse) {
	if req.Plan.Raw.IsNull() {
		return
	}
	if req.State.Raw.IsNull() {
		var pw, wo types.String
		resp.Diagnostics.Append(req.Config.GetAttribute(ctx, path.Root("password"), &pw)...)
		resp.Diagnostics.Append(req.Config.GetAttribute(ctx, path.Root("password_wo"), &wo)...)
		if !resp.Diagnostics.HasError() && pw.IsNull() && wo.IsNull() {
			resp.Diagnostics.AddAttributeError(path.Root("password_wo"), "Missing mailbox password",
				"Creating a mailbox needs password_wo (or the legacy password). To manage an existing "+
					"mailbox without its password, import it.")
		}
		return
	}
	var plan, state mailAccountModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() || !plan.Filters.Equal(state.Filters) {
		return
	}
	resp.Diagnostics.Append(resp.Plan.SetAttribute(ctx, path.Root("spam_filters"), state.SpamFilters)...)
}

func (r *mailAccountResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan mailAccountModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	copies := setToStrings(ctx, plan.CopyAddresses, &resp.Diagnostics)
	aliases := setToStrings(ctx, plan.SenderAliases, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	address := plan.LocalPart.ValueString() + "@" + plan.Domain.ValueString()

	if r.existsUnmanaged(ctx, address, &resp.Diagnostics) {
		return
	}

	clients := setToStrings(ctx, plan.AllowedClients, &resp.Diagnostics)
	responder := responderFromObject(ctx, plan.Responder, &resp.Diagnostics)
	password := createPassword(ctx, plan.Password, req.Config, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	login, err := r.client.Mail.CreateAccount(ctx, kasapi.MailAccount{
		LocalPart:     plan.LocalPart.ValueString(),
		Domain:        plan.Domain.ValueString(),
		CopyAddresses: copies,
		SenderAliases: aliases,
		AllowNets:     clients,
		Responder:     responder,
	}, password.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Failed to create mail account", err.Error())
		return
	}

	plan.ID = types.StringValue(login)
	plan.Address = types.StringValue(address)
	tflog.Debug(ctx, "created mail account", map[string]any{"id": login, "address": address})
	if resp.Diagnostics.Append(saveCreated(ctx, &resp.State, &plan)...); resp.Diagnostics.HasError() {
		return
	}

	r.applyAfterCreate(ctx, login, &plan, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}
	r.refresh(ctx, &plan, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

// createPassword returns the legacy password or else the configured
// password_wo, which the plan never carries.
func createPassword(ctx context.Context, legacy types.String, config tfsdk.Config, diags *diag.Diagnostics) types.String {
	if !legacy.IsNull() {
		return legacy
	}
	var wo types.String
	diags.Append(config.GetAttribute(ctx, path.Root("password_wo"), &wo)...)
	if !diags.HasError() && wo.ValueString() == "" {
		diags.AddAttributeError(path.Root("password_wo"), "Missing mailbox password",
			"Creating a mailbox needs password_wo (or the legacy password).")
	}
	return wo
}

// existsUnmanaged reports a mailbox that exists at KAS but not in the state,
// pointing at import instead of failing with a raw fault. Best-effort: a
// failed lookup returns false and lets Create surface the real error.
func (r *mailAccountResource) existsUnmanaged(ctx context.Context, address string, diags *diag.Diagnostics) bool {
	existing, err := r.client.Mail.ListAccounts(ctx)
	if err != nil {
		return false
	}
	for _, acc := range existing {
		if acc.Address() == address {
			diags.AddError(
				"Mail account already exists",
				fmt.Sprintf("A mailbox for %s already exists at KAS (login %s). Import it "+
					"instead of creating it:\n\n  terraform import allinkl_mail_account.<name> %s",
					address, acc.Login, acc.Login),
			)
			return true
		}
	}
	return false
}

// applyAfterCreate sets what add_mailaccount cannot: KAS creates every mailbox
// active with webmail autologin on and no filters.
func (r *mailAccountResource) applyAfterCreate(ctx context.Context, login string, plan *mailAccountModel, diags *diag.Diagnostics) {
	if state := plan.State.ValueString(); state != "active" {
		if err := r.client.Mail.UpdateState(ctx, login, mailStates[state]); err != nil {
			diags.AddError("Failed to set mailbox state", err.Error())
			return
		}
	}
	if !plan.WebmailAutologin.ValueBool() {
		if err := r.client.Mail.UpdateWebmailAutologin(ctx, login, false); err != nil {
			diags.AddError("Failed to set webmail autologin", err.Error())
			return
		}
	}
	if filters := filtersFrom(ctx, plan.Filters, diags); len(filters) > 0 {
		if err := r.client.Mail.SetFilters(ctx, login, filters); err != nil {
			diags.AddError("Failed to set mail filters", err.Error())
		}
	}
}

// refresh reads the mailbox from KAS into the model.
func (r *mailAccountResource) refresh(ctx context.Context, m *mailAccountModel, diags *diag.Diagnostics) {
	acc, err := r.client.Mail.GetAccount(ctx, m.ID.ValueString())
	if err != nil {
		diags.AddError("Failed to read mail account", err.Error())
		return
	}
	m.fill(ctx, acc, diags)
}

// fill copies the state KAS reports into the model. KAS reports neither the
// password nor the filters as configured, so both stay as they are.
func (m *mailAccountModel) fill(ctx context.Context, acc *kasapi.MailAccount, diags *diag.Diagnostics) {
	m.LocalPart = types.StringValue(acc.LocalPart)
	m.Domain = types.StringValue(acc.Domain)
	m.Address = types.StringValue(acc.Address())
	m.CopyAddresses = refreshSet(ctx, m.CopyAddresses, acc.CopyAddresses, diags)
	m.SenderAliases = refreshSet(ctx, m.SenderAliases, acc.SenderAliases, diags)
	m.AllowedClients = refreshSet(ctx, m.AllowedClients, acc.AllowNets, diags)
	m.State = types.StringValue(mailStateName(acc.State))
	m.WebmailAutologin = types.BoolValue(acc.WebmailAutologin)
	m.Responder = responderObject(ctx, acc.Responder, m.Responder, diags)
	m.SpamFilters = stringsToList(ctx, acc.SpamFilters, diags)
	if m.SpamFilters.IsNull() {
		m.SpamFilters = types.ListValueMust(types.StringType, nil)
	}
}

func (r *mailAccountResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state mailAccountModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	acc, err := r.client.Mail.GetAccount(ctx, state.ID.ValueString())
	if errors.Is(err, kasapi.ErrNotFound) {
		resp.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		resp.Diagnostics.AddError("Failed to read mail account", err.Error())
		return
	}

	state.fill(ctx, acc, &resp.Diagnostics)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *mailAccountResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state mailAccountModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	var wo types.String
	resp.Diagnostics.Append(req.Config.GetAttribute(ctx, path.Root("password_wo"), &wo)...)
	if resp.Diagnostics.HasError() {
		return
	}

	for _, u := range r.updates(ctx, state.ID.ValueString(), &plan, &state, wo, &resp.Diagnostics) {
		if !u.changed {
			continue
		}
		if err := u.apply(); err != nil {
			resp.Diagnostics.AddError(u.summary, err.Error())
		}
		if resp.Diagnostics.HasError() {
			return
		}
	}

	plan.ID = state.ID
	r.refresh(ctx, &plan, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

// mailUpdate is one KAS call of an update, made when its attribute changed.
type mailUpdate struct {
	changed bool
	summary string
	apply   func() error
}

// updates lists the KAS calls that move a mailbox from state to plan, in order.
// wo is the configured password_wo, which the plan never carries.
func (r *mailAccountResource) updates(ctx context.Context, login string, plan, state *mailAccountModel, wo types.String, diags *diag.Diagnostics) []mailUpdate {
	mail := r.client.Mail
	// set converts a set attribute first; a conversion error lands in diags.
	set := func(l types.Set, call func([]string) error) func() error {
		return func() error {
			v := setToStrings(ctx, l, diags)
			if diags.HasError() {
				return nil
			}
			return call(v)
		}
	}
	return []mailUpdate{
		// A removed password leaves the KAS password as it is.
		{!plan.Password.IsNull() && !plan.Password.Equal(state.Password), "Failed to update mailbox password", func() error {
			return mail.UpdatePassword(ctx, login, plan.Password.ValueString())
		}},
		{!plan.PasswordWOVer.IsNull() && !plan.PasswordWOVer.Equal(state.PasswordWOVer), "Failed to update mailbox password", func() error {
			if wo.IsNull() || wo.IsUnknown() {
				return errors.New("password_wo_version changed but password_wo is not set")
			}
			return mail.UpdatePassword(ctx, login, wo.ValueString())
		}},
		{!plan.CopyAddresses.Equal(state.CopyAddresses), "Failed to update copy addresses", set(plan.CopyAddresses, func(v []string) error {
			return mail.UpdateCopyAddresses(ctx, login, v)
		})},
		{!plan.SenderAliases.Equal(state.SenderAliases), "Failed to update sender aliases", set(plan.SenderAliases, func(v []string) error {
			return mail.UpdateSenderAliases(ctx, login, v)
		})},
		{!plan.AllowedClients.Equal(state.AllowedClients), "Failed to update allowed clients", set(plan.AllowedClients, func(v []string) error {
			return mail.UpdateAllowNets(ctx, login, v)
		})},
		{!plan.State.Equal(state.State), "Failed to update mailbox state", func() error {
			return mail.UpdateState(ctx, login, mailStates[plan.State.ValueString()])
		}},
		{!plan.WebmailAutologin.Equal(state.WebmailAutologin), "Failed to update webmail autologin", func() error {
			return mail.UpdateWebmailAutologin(ctx, login, plan.WebmailAutologin.ValueBool())
		}},
		{!plan.Responder.Equal(state.Responder), "Failed to update responder", func() error {
			responder := responderFromObject(ctx, plan.Responder, diags)
			if diags.HasError() {
				return nil
			}
			return mail.UpdateResponder(ctx, login, responder)
		}},
		{!plan.Filters.Equal(state.Filters), "Failed to update mail filters", func() error {
			filters := filtersFrom(ctx, plan.Filters, diags)
			if diags.HasError() {
				return nil
			}
			if len(filters) == 0 {
				return mail.DeleteFilters(ctx, login)
			}
			return mail.SetFilters(ctx, login, filters)
		}},
	}
}

func (r *mailAccountResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state mailAccountModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	err := r.client.Mail.DeleteAccount(ctx, state.ID.ValueString())
	if err != nil && !errors.Is(err, kasapi.ErrNotFound) {
		resp.Diagnostics.AddError("Failed to delete mail account", err.Error())
	}
}

// ImportState supports `terraform import allinkl_mail_account.info m1234567`.
// Without a password in the configuration the KAS password stays as it is;
// `password` or `password_wo_version` set it on the next apply.
func (r *mailAccountResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

// UpgradeState moves older state to version 2. Version 0 (provider 0.4.x
// and older) required a password; version 1 (0.5.x) held `filters` as
// strings and the address lists as lists. The JSON of a list reads as a set,
// so only the filters and the password need work.
func (r *mailAccountResource) UpgradeState(context.Context) map[int64]resource.StateUpgrader {
	return map[int64]resource.StateUpgrader{
		0: {StateUpgrader: upgradeMailAccountV0},
		1: {StateUpgrader: upgradeMailAccountV1},
	}
}

// upgradeMailAccountV0 drops the stored password, then upgrades as from
// version 1. The upgrader cannot see the configuration: configurations with
// password_wo or without a password keep none, and a legacy password is set
// again on the next apply.
func upgradeMailAccountV0(_ context.Context, req resource.UpgradeStateRequest, resp *resource.UpgradeStateResponse) {
	raw, ok := rawState(req, resp)
	if !ok {
		return
	}
	for _, k := range []string{"password", "password_wo", "password_wo_version"} {
		raw[k] = json.RawMessage("null")
	}
	upgradeMailFilters(raw, resp)
}

// upgradeMailAccountV1 turns the filter strings into objects.
func upgradeMailAccountV1(_ context.Context, req resource.UpgradeStateRequest, resp *resource.UpgradeStateResponse) {
	raw, ok := rawState(req, resp)
	if !ok {
		return
	}
	upgradeMailFilters(raw, resp)
}

// upgradeMailFilters rewrites the version 1 filter entries `name` and
// `name:action`, where action is `delete`, `mark`, `move=<folder>` or
// `forward=<address>`, as objects, and writes the state.
func upgradeMailFilters(raw map[string]json.RawMessage, resp *resource.UpgradeStateResponse) {
	if f, ok := raw["filters"]; ok && string(f) != "null" {
		var entries []string
		if err := json.Unmarshal(f, &entries); err != nil {
			resp.Diagnostics.AddError("Unreadable prior state", "The mail account filters are not a list of strings.")
			return
		}
		out := make([]mailFilterJSON, 0, len(entries))
		for _, e := range entries {
			out = append(out, parseMailFilter(e))
		}
		b, err := json.Marshal(out)
		if err != nil {
			resp.Diagnostics.AddError("Failed to upgrade state", err.Error())
			return
		}
		raw["filters"] = b
	}
	writeState(raw, resp)
}

// mailFilterJSON is the state encoding of one `filters` object.
type mailFilterJSON struct {
	Name   string  `json:"name"`
	Action *string `json:"action"`
	Target *string `json:"target"`
}

// parseMailFilter splits a version 1 filter string. An action the
// provider did not accept before stays whole in `action`, so the next plan
// reports it instead of losing it.
func parseMailFilter(e string) mailFilterJSON {
	name, action, ok := strings.Cut(e, ":")
	out := mailFilterJSON{Name: name}
	if !ok || action == "" {
		return out
	}
	kind, target, hasTarget := strings.Cut(action, "=")
	if _, known := mailFilterActions[kind]; !known || hasTarget != mailFilterActions[kind] {
		out.Action = &action
		return out
	}
	out.Action = &kind
	if hasTarget {
		out.Target = &target
	}
	return out
}
