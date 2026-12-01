// Copyright (c) 2026 Johannes Küber
// SPDX-License-Identifier: MPL-2.0
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, You can obtain one at https://mozilla.org/MPL/2.0/.

package provider

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"

	"github.com/johnnycube/kasapi"
)

var (
	_ resource.Resource                = (*subdomainResource)(nil)
	_ resource.ResourceWithConfigure   = (*subdomainResource)(nil)
	_ resource.ResourceWithImportState = (*subdomainResource)(nil)
)

func NewSubdomainResource() resource.Resource {
	return &subdomainResource{}
}

type subdomainResource struct {
	client *kasapi.Client
}

type subdomainModel struct {
	ID             types.String `tfsdk:"id"`
	Name           types.String `tfsdk:"name"`
	Domain         types.String `tfsdk:"domain"`
	Path           types.String `tfsdk:"path"`
	RedirectStatus types.Int64  `tfsdk:"redirect_status"`
	PHPVersion     types.String `tfsdk:"php_version"`
	Active         types.Bool   `tfsdk:"active"`
	TLS            types.Object `tfsdk:"tls"`
}

func (m subdomainModel) settings() hostSettingsModel {
	return hostSettingsModel{Path: m.Path, RedirectStatus: m.RedirectStatus, PHPVersion: m.PHPVersion, Active: m.Active}
}

// fill copies the state KAS reports into the model.
func (m *subdomainModel) fill(ctx context.Context, sub *kasapi.Subdomain, diags *diag.Diagnostics) {
	if sub.Path != "" {
		m.Path = types.StringValue(sub.Path)
	}
	m.RedirectStatus = types.Int64Value(int64(sub.RedirectStatus))
	m.PHPVersion = types.StringValue(sub.PHPVersion)
	m.Active = types.BoolValue(sub.Active)
	m.TLS = tlsObject(ctx, sub.TLS, diags)
}

func (r *subdomainResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_subdomain"
}

func (r *subdomainResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	attrs := hostSettingsAttributes()
	attrs["active"] = schema.BoolAttribute{
		Optional:            true,
		Computed:            true,
		Default:             booldefault.StaticBool(true),
		MarkdownDescription: descActive + " KAS creates every subdomain active; `false` is applied right after creation.",
	}
	for k, v := range map[string]schema.Attribute{
		"id": schema.StringAttribute{
			Computed:            true,
			MarkdownDescription: "Full host name (`name.domain`).",
			PlanModifiers: []planmodifier.String{
				stringplanmodifier.UseStateForUnknown(),
			},
		},
		"name": schema.StringAttribute{
			Required:            true,
			MarkdownDescription: "Subdomain label, e.g. `blog`. Changing it forces a new subdomain.",
			Validators: []validator.String{
				stringvalidator.LengthAtLeast(1),
			},
			PlanModifiers: []planmodifier.String{
				stringplanmodifier.RequiresReplace(),
			},
		},
		"domain": schema.StringAttribute{
			Required:            true,
			MarkdownDescription: "Parent domain hosted in the KAS account. Changing it forces a new subdomain.",
			Validators: []validator.String{
				stringvalidator.LengthAtLeast(3),
			},
			PlanModifiers: []planmodifier.String{
				stringplanmodifier.RequiresReplace(),
			},
		},
		"path": schema.StringAttribute{
			Optional:            true,
			Computed:            true,
			Default:             stringdefault.StaticString("/"),
			MarkdownDescription: "Document root path relative to the account root, e.g. `/blog/`, or the redirect target URL when `redirect_status` is set.",
		},
	} {
		attrs[k] = v
	}
	resp.Schema = schema.Schema{
		MarkdownDescription: "Manages a subdomain at all-inkl.com (KAS): its document root or redirect, PHP version and activation.",
		Attributes:          attrs,
	}
}

func (r *subdomainResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

func (r *subdomainResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan subdomainModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	hs := plan.settings().changes(nil)
	hs.Active = nil
	err := r.client.Subdomains.Create(ctx, plan.Name.ValueString(), plan.Domain.ValueString(), hs)
	if err != nil {
		resp.Diagnostics.AddError("Failed to create subdomain", err.Error())
		return
	}
	plan.ID = types.StringValue(plan.Name.ValueString() + "." + plan.Domain.ValueString())
	tflog.Debug(ctx, "created subdomain", map[string]any{"id": plan.ID.ValueString()})
	if resp.Diagnostics.Append(saveCreated(ctx, &resp.State, &plan)...); resp.Diagnostics.HasError() {
		return
	}

	if !plan.Active.ValueBool() {
		off := false
		if err := r.client.Subdomains.Update(ctx, plan.ID.ValueString(), kasapi.HostSettings{Active: &off}); err != nil {
			resp.Diagnostics.AddError("Failed to deactivate subdomain", err.Error())
			return
		}
	}

	sub, err := r.client.Subdomains.Get(ctx, plan.ID.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Failed to read subdomain after creation", err.Error())
		return
	}
	plan.fill(ctx, sub, &resp.Diagnostics)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *subdomainResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state subdomainModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	tflog.Trace(ctx, "reading subdomain", map[string]any{"id": state.ID.ValueString()})

	sub, err := r.client.Subdomains.Get(ctx, state.ID.ValueString())
	if errors.Is(err, kasapi.ErrNotFound) {
		resp.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		resp.Diagnostics.AddError("Failed to read subdomain", err.Error())
		return
	}

	state.fill(ctx, sub, &resp.Diagnostics)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *subdomainResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state subdomainModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	current := state.settings()
	if hs := plan.settings().changes(&current); !hostSettingsEmpty(hs) {
		if err := r.client.Subdomains.Update(ctx, state.ID.ValueString(), hs); err != nil {
			resp.Diagnostics.AddError("Failed to update subdomain", err.Error())
			return
		}
	}

	plan.ID = state.ID
	tflog.Debug(ctx, "updated subdomain", map[string]any{"id": plan.ID.ValueString()})
	sub, err := r.client.Subdomains.Get(ctx, state.ID.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Failed to read subdomain after update", err.Error())
		return
	}
	plan.fill(ctx, sub, &resp.Diagnostics)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *subdomainResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state subdomainModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	err := r.client.Subdomains.Delete(ctx, state.ID.ValueString())
	if err != nil && !errors.Is(err, kasapi.ErrNotFound) {
		resp.Diagnostics.AddError("Failed to delete subdomain", err.Error())
		return
	}
	tflog.Debug(ctx, "deleted subdomain", map[string]any{"id": state.ID.ValueString()})
}

// ImportState supports `terraform import allinkl_subdomain.blog blog.example.com`.
// The longest domain of the account that ends the host name becomes
// `domain`, the rest `name` — so `a.b.example.com` splits into `a.b` and
// `example.com`, and `blog.example.co.uk` into `blog` and `example.co.uk`.
func (r *subdomainResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	domains, err := r.client.Domains.List(ctx)
	if err != nil {
		resp.Diagnostics.AddError("Failed to list domains", err.Error())
		return
	}
	names := make([]string, 0, len(domains))
	for _, d := range domains {
		names = append(names, d.Name)
	}
	name, domain, ok := splitSubdomain(req.ID, names)
	if !ok {
		resp.Diagnostics.AddError("Invalid import id",
			fmt.Sprintf("Expected the full host name of a subdomain, e.g. blog.example.com; %q does not end in a "+
				"domain of this KAS account.", req.ID))
		return
	}
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), req.ID)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("name"), name)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("domain"), domain)...)
}

// splitSubdomain splits fqdn at the longest of domains that ends it, letter
// case ignored. The host name keeps its spelling.
func splitSubdomain(fqdn string, domains []string) (name, domain string, ok bool) {
	lower := strings.ToLower(fqdn)
	for _, d := range domains {
		suffix := "." + strings.ToLower(d)
		if strings.HasSuffix(lower, suffix) && len(lower) > len(suffix) && len(d) > len(domain) {
			name, domain, ok = fqdn[:len(fqdn)-len(suffix)], fqdn[len(fqdn)-len(d):], true
		}
	}
	return name, domain, ok
}
