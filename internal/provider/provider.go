// Copyright (c) 2026 Johannes Küber
// SPDX-License-Identifier: MPL-2.0
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, You can obtain one at https://mozilla.org/MPL/2.0/.

package provider

import (
	"context"
	"fmt"
	"os"
	"strconv"

	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/provider/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"

	"github.com/johnnycube/kasapi"
)

// Ensure the implementation satisfies the framework interfaces.
var _ provider.Provider = (*allinklProvider)(nil)

type allinklProvider struct {
	version string
}

type allinklProviderModel struct {
	Login           types.String `tfsdk:"login"`
	Password        types.String `tfsdk:"password"`
	AuthType        types.String `tfsdk:"auth_type"`
	OTP             types.String `tfsdk:"otp"`
	SessionLifetime types.Int64  `tfsdk:"session_lifetime"`
}

// New returns the provider factory used by main.go and acceptance tests.
func New(version string) func() provider.Provider {
	return func() provider.Provider {
		return &allinklProvider{version: version}
	}
}

func (p *allinklProvider) Metadata(_ context.Context, _ provider.MetadataRequest, resp *provider.MetadataResponse) {
	resp.TypeName = "allinkl"
	resp.Version = p.version
}

func (p *allinklProvider) Schema(_ context.Context, _ provider.SchemaRequest, resp *provider.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Manage all-inkl.com (KAS) resources via the KAS SOAP API. " +
			"Unofficial, community-maintained provider; not affiliated with, endorsed by, " +
			"or supported by all-inkl.com (Neue Medien Münnich GmbH).",
		Attributes: map[string]schema.Attribute{
			"login": schema.StringAttribute{
				Optional:            true,
				MarkdownDescription: "KAS login (e.g. `w0123456`). Can also be set via the `KAS_LOGIN` environment variable.",
			},
			"password": schema.StringAttribute{
				Optional:            true,
				Sensitive:           true,
				MarkdownDescription: "KAS account or API password. Can also be set via the `KAS_PASSWORD` environment variable.",
			},
			"auth_type": schema.StringAttribute{
				Optional:            true,
				MarkdownDescription: "How credentials are sent when creating the API session: `sha1` (default) or `plain`. Can also be set via `KAS_AUTH_TYPE`.",
				Validators: []validator.String{
					stringvalidator.OneOf(string(kasapi.AuthSHA1), string(kasapi.AuthPlain)),
				},
			},
			"otp": schema.StringAttribute{
				Optional:  true,
				Sensitive: true,
				MarkdownDescription: "One-time PIN for a KAS account with two-factor authentication. Can also be set via " +
					"`KAS_OTP`. A PIN is valid for one login, so this suits a single run; an unattended " +
					"pipeline needs an account without two-factor authentication.",
			},
			"session_lifetime": schema.Int64Attribute{
				Optional: true,
				MarkdownDescription: "API session lifetime in seconds, 1-30000. Left unset, the `KAS_SESSION_LIFETIME` " +
					"environment variable applies, and without it 1800.",
				Validators: []validator.Int64{
					int64validator.Between(1, kasapi.MaxSessionLifetime),
				},
			},
		},
	}
}

func (p *allinklProvider) Configure(ctx context.Context, req provider.ConfigureRequest, resp *provider.ConfigureResponse) {
	var data allinklProviderModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if resp.Diagnostics.Append(data.unknownAttributes()...); resp.Diagnostics.HasError() {
		return
	}
	login := firstNonEmpty(data.Login.ValueString(), os.Getenv("KAS_LOGIN"))
	password := firstNonEmpty(data.Password.ValueString(), os.Getenv("KAS_PASSWORD"))
	authType := firstNonEmpty(data.AuthType.ValueString(), os.Getenv("KAS_AUTH_TYPE"), string(kasapi.AuthSHA1))

	if login == "" {
		resp.Diagnostics.AddAttributeError(path.Root("login"),
			"Missing KAS login",
			"Set the `login` provider attribute or the KAS_LOGIN environment variable.")
	}
	if password == "" {
		resp.Diagnostics.AddAttributeError(path.Root("password"),
			"Missing KAS password",
			"Set the `password` provider attribute or the KAS_PASSWORD environment variable.")
	}
	if resp.Diagnostics.HasError() {
		return
	}

	sessionLifetime, err := data.sessionLifetime()
	if err != nil {
		resp.Diagnostics.AddAttributeError(path.Root("session_lifetime"), "Invalid KAS_SESSION_LIFETIME", err.Error())
		return
	}

	cfg := kasapi.Config{
		Login:           login,
		Password:        password,
		AuthType:        kasapi.AuthType(authType),
		SessionLifetime: sessionLifetime,
		UserAgent:       "terraform-provider-allinkl/" + p.version,
		// Endpoint overrides are intentionally env-only (not schema
		// attributes): they exist for acceptance tests against the fake KAS
		// server, and keeping them out of the schema prevents configs from
		// silently redirecting credentials to a third-party host.
		APIEndpoint:  os.Getenv("KAS_API_ENDPOINT"),
		AuthEndpoint: os.Getenv("KAS_AUTH_ENDPOINT"),
	}
	if otp := firstNonEmpty(data.OTP.ValueString(), os.Getenv("KAS_OTP")); otp != "" {
		// A PIN is single-use. It serves the first login; a later
		// re-authentication in the same run cannot ask for a fresh one.
		cfg.OTP = func(context.Context) (string, error) { return otp, nil }
	}
	client, err := kasapi.New(cfg)
	if err != nil {
		resp.Diagnostics.AddError("Unable to create KAS API client", err.Error())
		return
	}

	// One shared client for all resources and data sources.
	resp.ResourceData = client
	resp.DataSourceData = client

	tflog.Debug(ctx, "configured KAS API client", map[string]any{
		"login":     login,
		"auth_type": authType,
	})
}

func (p *allinklProvider) Resources(_ context.Context) []func() resource.Resource {
	return []func() resource.Resource{
		NewDNSRecordResource,
		NewMailAccountResource,
		NewMailForwardResource,
		NewSubdomainResource,
		NewDomainSettingsResource,
		NewTLSCertificateResource,
		NewFTPUserResource,
		NewDatabaseResource,
		NewCronjobResource,
		NewDDNSUserResource,
	}
}

func (p *allinklProvider) DataSources(_ context.Context) []func() datasource.DataSource {
	return []func() datasource.DataSource{
		NewDNSRecordsDataSource,
		NewDomainsDataSource,
		NewSubdomainsDataSource,
		NewFTPUsersDataSource,
		NewDatabasesDataSource,
		NewCronjobsDataSource,
		NewDDNSUsersDataSource,
		NewMailFiltersDataSource,
	}
}

// unknownAttributes reports each attribute whose value is not known at
// configure time. An unknown value would otherwise read as empty and fall
// through to the environment, ending in a misleading "Missing KAS login".
func (m allinklProviderModel) unknownAttributes() diag.Diagnostics {
	var diags diag.Diagnostics
	for _, a := range []struct {
		name, env string
		unknown   bool
	}{
		{"login", "KAS_LOGIN", m.Login.IsUnknown()},
		{"password", "KAS_PASSWORD", m.Password.IsUnknown()},
		{"auth_type", "KAS_AUTH_TYPE", m.AuthType.IsUnknown()},
		{"otp", "KAS_OTP", m.OTP.IsUnknown()},
		{"session_lifetime", "KAS_SESSION_LIFETIME", m.SessionLifetime.IsUnknown()},
	} {
		if a.unknown {
			diags.AddAttributeError(path.Root(a.name),
				"Unknown provider attribute "+a.name,
				fmt.Sprintf("The value of `%s` is not known until apply, but the provider needs it to configure "+
					"the KAS client. Set it to a value known at plan time, or leave it out and use the %s "+
					"environment variable.", a.name, a.env))
		}
	}
	return diags
}

// sessionLifetime returns the configured session lifetime, or the one from
// KAS_SESSION_LIFETIME when the attribute is unset.
func (m allinklProviderModel) sessionLifetime() (int, error) {
	if !m.SessionLifetime.IsNull() {
		return int(m.SessionLifetime.ValueInt64()), nil
	}
	return parseSessionLifetime(os.Getenv("KAS_SESSION_LIFETIME"))
}

// parseSessionLifetime parses the KAS_SESSION_LIFETIME environment variable.
// The empty string yields 0, which leaves the choice to kasapi's default.
func parseSessionLifetime(v string) (int, error) {
	if v == "" {
		return 0, nil
	}
	n, err := strconv.Atoi(v)
	if err != nil || n < 1 || n > kasapi.MaxSessionLifetime {
		return 0, fmt.Errorf("KAS_SESSION_LIFETIME is %q; it must be a whole number of seconds from 1 to %d",
			v, kasapi.MaxSessionLifetime)
	}
	return n, nil
}

func firstNonEmpty(values ...string) string {
	for _, v := range values {
		if v != "" {
			return v
		}
	}
	return ""
}
