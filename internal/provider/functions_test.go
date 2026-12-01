// Copyright (c) 2026 Johannes Küber
// SPDX-License-Identifier: MPL-2.0
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, You can obtain one at https://mozilla.org/MPL/2.0/.

package provider

import (
	"context"
	"reflect"
	"testing"
	"time"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"

	"github.com/johnnycube/kasapi"
)

// Unit tests of the pure conversions and comparisons; they run without
// TF_ACC.

func TestDNSDataEqual(t *testing.T) {
	tests := []struct {
		typ, a, b string
		want      bool
	}{
		{"A", "203.0.113.10", "203.0.113.10", true},
		{"A", "203.0.113.10", "203.0.113.11", false},
		{"A", "203.0.113.10.", "203.0.113.10", false},
		{"CNAME", "target.example.com", "target.example.com.", true},
		{"CNAME", "target.example.com.", "target.example.com", true},
		{"CNAME", "Target.Example.com", "target.example.com.", true},
		{"CNAME", "target.example.com", "other.example.com.", false},
		{"cname", "target.example.com", "target.example.com.", true},
		{"MX", "mx.example.com", "mx.example.com.", true},
		{"NS", "ns1.example.net.", "ns1.example.net", true},
		{"SRV", "0 5060 sip.example.com", "0 5060 sip.example.com.", true},
		{"SRV", "0 5060 sip.example.com", "0 5061 sip.example.com.", false},
		{"TXT", "v=spf1 -all", `"v=spf1 -all"`, true},
		{"TXT", `"v=spf1 -all"`, "v=spf1 -all", true},
		{"TXT", "v=spf1 -all", "v=spf1 ~all", false},
		{"TXT", "v=spf1", "V=SPF1", false},
		{"TXT", `"`, `"`, true},
		{"TXT", `"`, ``, false},
		{"TXT", "a.", "a", false},
		{"CAA", `0 issue "letsencrypt.org"`, `0 issue letsencrypt.org`, false},
	}
	for _, tt := range tests {
		if got := dnsDataEqual(tt.typ, tt.a, tt.b); got != tt.want {
			t.Errorf("dnsDataEqual(%q, %q, %q) = %v, want %v", tt.typ, tt.a, tt.b, got, tt.want)
		}
	}
}

func TestDNSNameEqual(t *testing.T) {
	tests := []struct {
		a, b string
		want bool
	}{
		{"www", "www", true},
		{"www", "www.", true},
		{"WWW", "www", true},
		{"", "@", true},
		{"", "", true},
		{"_acme-challenge.www", "_acme-challenge.www", true},
		{"www", "web", false},
		{"", "www", false},
	}
	for _, tt := range tests {
		if got := dnsNameEqual(tt.a, tt.b); got != tt.want {
			t.Errorf("dnsNameEqual(%q, %q) = %v, want %v", tt.a, tt.b, got, tt.want)
		}
	}
}

func TestDNSRecordModelFill(t *testing.T) {
	m := dnsRecordModel{
		Name: types.StringValue("www"), Type: types.StringValue("CNAME"),
		Data: types.StringValue("target.example.com"), Aux: types.Int64Value(0),
	}
	m.fill(&kasapi.DNSRecord{Name: "www", Type: "CNAME", Data: "target.example.com.", Aux: 0})
	if got := m.Data.ValueString(); got != "target.example.com" {
		t.Errorf("data = %q, want the configured spelling kept", got)
	}

	m.fill(&kasapi.DNSRecord{Name: "web", Type: "CNAME", Data: "other.example.com.", Aux: 5})
	if m.Name.ValueString() != "web" || m.Data.ValueString() != "other.example.com." || m.Aux.ValueInt64() != 5 {
		t.Errorf("drift not taken over: %+v", m)
	}

	var unknown dnsRecordModel
	unknown.Name, unknown.Data = types.StringUnknown(), types.StringNull()
	unknown.fill(&kasapi.DNSRecord{Name: "", Type: "TXT", Data: `"x"`})
	if unknown.Name.ValueString() != "" || unknown.Data.ValueString() != `"x"` || unknown.Type.ValueString() != "TXT" {
		t.Errorf("unknown or null values not replaced: %+v", unknown)
	}
}

func TestFiltersFrom(t *testing.T) {
	ctx := context.Background()
	str := func(v string) types.String {
		if v == "" {
			return types.StringNull()
		}
		return types.StringValue(v)
	}
	set := func(entries ...[3]string) types.Set {
		elems := make([]attr.Value, 0, len(entries))
		for _, e := range entries {
			elems = append(elems, types.ObjectValueMust(mailFilterAttrTypes, map[string]attr.Value{
				"name": str(e[0]), "action": str(e[1]), "target": str(e[2]),
			}))
		}
		return types.SetValueMust(types.ObjectType{AttrTypes: mailFilterAttrTypes}, elems)
	}
	tests := []struct {
		in   types.Set
		want []kasapi.MailFilter
	}{
		{types.SetNull(types.ObjectType{AttrTypes: mailFilterAttrTypes}), nil},
		{set([3]string{"rspamd"}), []kasapi.MailFilter{{Name: "rspamd"}}},
		{set([3]string{"content", "delete"}), []kasapi.MailFilter{{Name: "content", Action: "delete"}}},
		{set([3]string{"content", "move", "Junk"}), []kasapi.MailFilter{{Name: "content", Action: "move=Junk"}}},
		{set([3]string{"content", "forward", "spam@example.com"}), []kasapi.MailFilter{{Name: "content", Action: "forward=spam@example.com"}}},
	}
	for _, tt := range tests {
		var diags diag.Diagnostics
		if got := filtersFrom(ctx, tt.in, &diags); !reflect.DeepEqual(got, tt.want) || diags.HasError() {
			t.Errorf("filtersFrom(%v) = %+v (%v), want %+v", tt.in, got, diags, tt.want)
		}
	}
}

func TestParseMailFilter(t *testing.T) {
	p := func(s string) *string { return &s }
	tests := []struct {
		in   string
		want mailFilterJSON
	}{
		{"rspamd", mailFilterJSON{Name: "rspamd"}},
		{"content:delete", mailFilterJSON{Name: "content", Action: p("delete")}},
		{"content:mark", mailFilterJSON{Name: "content", Action: p("mark")}},
		{"content:move=Junk", mailFilterJSON{Name: "content", Action: p("move"), Target: p("Junk")}},
		{"content:forward=a@example.com", mailFilterJSON{Name: "content", Action: p("forward"), Target: p("a@example.com")}},
		// Not accepted before; kept whole so the next plan shows it.
		{"content:move", mailFilterJSON{Name: "content", Action: p("move")}},
		{"content:Spam", mailFilterJSON{Name: "content", Action: p("Spam")}},
		{"content:delete=x", mailFilterJSON{Name: "content", Action: p("delete=x")}},
	}
	for _, tt := range tests {
		if got := parseMailFilter(tt.in); !reflect.DeepEqual(got, tt.want) {
			t.Errorf("parseMailFilter(%q) = %+v, want %+v", tt.in, got, tt.want)
		}
	}
}

func TestMailStateName(t *testing.T) {
	tests := []struct {
		in   kasapi.MailState
		want string
	}{
		{kasapi.MailActive, "active"},
		{kasapi.MailReceiveDisabled, "receive_disabled"},
		{kasapi.MailForbidden, "forbidden"},
		{kasapi.MailState("X"), "X"},
	}
	for _, tt := range tests {
		if got := mailStateName(tt.in); got != tt.want {
			t.Errorf("mailStateName(%q) = %q, want %q", tt.in, got, tt.want)
		}
	}
}

func TestHostSettingsChanges(t *testing.T) {
	ptrInt := func(v int) *int { return &v }
	ptrBool := func(v bool) *bool { return &v }
	base := hostSettingsModel{
		Path: types.StringValue("/blog/"), RedirectStatus: types.Int64Value(0),
		PHPVersion: types.StringValue("8.4"), Active: types.BoolValue(true),
	}
	with := func(f func(*hostSettingsModel)) hostSettingsModel {
		m := base
		f(&m)
		return m
	}
	tests := []struct {
		name  string
		plan  hostSettingsModel
		state *hostSettingsModel
		want  kasapi.HostSettings
	}{
		{"create sends every set attribute", base, nil,
			kasapi.HostSettings{Path: "/blog/", RedirectStatus: ptrInt(0), PHPVersion: "8.4", Active: ptrBool(true)}},
		{"create skips null and unknown", hostSettingsModel{Path: types.StringNull(), RedirectStatus: types.Int64Unknown(),
			PHPVersion: types.StringUnknown(), Active: types.BoolNull()}, nil, kasapi.HostSettings{}},
		{"no change", base, &base, kasapi.HostSettings{}},
		{"path only", with(func(m *hostSettingsModel) { m.Path = types.StringValue("/new/") }), &base,
			kasapi.HostSettings{Path: "/new/"}},
		{"redirect resends the path", with(func(m *hostSettingsModel) { m.RedirectStatus = types.Int64Value(301) }), &base,
			kasapi.HostSettings{Path: "/blog/", RedirectStatus: ptrInt(301)}},
		{"php only", with(func(m *hostSettingsModel) { m.PHPVersion = types.StringValue("8.3") }), &base,
			kasapi.HostSettings{PHPVersion: "8.3"}},
		{"deactivate", with(func(m *hostSettingsModel) { m.Active = types.BoolValue(false) }), &base,
			kasapi.HostSettings{Active: ptrBool(false)}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.plan.changes(tt.state)
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("changes() = %+v, want %+v", got, tt.want)
			}
			if empty := hostSettingsEmpty(got); empty != reflect.DeepEqual(tt.want, kasapi.HostSettings{}) {
				t.Errorf("hostSettingsEmpty() = %v for %+v", empty, got)
			}
		})
	}
}

func TestSamePEM(t *testing.T) {
	a := "-----BEGIN CERTIFICATE-----\nMIIB\nAAAA\n-----END CERTIFICATE-----\n"
	tests := []struct {
		b    string
		want bool
	}{
		{a, true},
		{"-----BEGIN CERTIFICATE-----\r\nMIIB\r\nAAAA\r\n-----END CERTIFICATE-----", true},
		{"  -----BEGIN CERTIFICATE-----\nMIIBAAAA\n-----END CERTIFICATE-----  ", true},
		{"-----BEGIN CERTIFICATE-----\nMIIB\nAAAB\n-----END CERTIFICATE-----\n", false},
	}
	for _, tt := range tests {
		if got := samePEM(a, tt.b); got != tt.want {
			t.Errorf("samePEM(a, %q) = %v, want %v", tt.b, got, tt.want)
		}
	}
}

func TestParseSessionLifetime(t *testing.T) {
	tests := []struct {
		in      string
		want    int
		wantErr bool
	}{
		{"", 0, false},
		{"1", 1, false},
		{"1800", 1800, false},
		{"30000", 30000, false},
		{"0", 0, true},
		{"-5", 0, true},
		{"30001", 0, true},
		{"30m", 0, true},
		{" 60", 0, true},
	}
	for _, tt := range tests {
		got, err := parseSessionLifetime(tt.in)
		if (err != nil) != tt.wantErr || got != tt.want {
			t.Errorf("parseSessionLifetime(%q) = %d, %v; want %d, error %v", tt.in, got, err, tt.want, tt.wantErr)
		}
	}
}

func TestFirstNonEmpty(t *testing.T) {
	tests := []struct {
		in   []string
		want string
	}{
		{nil, ""},
		{[]string{"", ""}, ""},
		{[]string{"", "b", "c"}, "b"},
		{[]string{"a", "b"}, "a"},
	}
	for _, tt := range tests {
		if got := firstNonEmpty(tt.in...); got != tt.want {
			t.Errorf("firstNonEmpty(%q) = %q, want %q", tt.in, got, tt.want)
		}
	}
}

func TestSetConversions(t *testing.T) {
	ctx := context.Background()
	var diags diag.Diagnostics
	if l := stringsToList(ctx, nil, &diags); !l.IsNull() {
		t.Errorf("stringsToList(nil) = %v, want null", l)
	}
	if s := stringsToSet(ctx, nil, &diags); !s.IsNull() {
		t.Errorf("stringsToSet(nil) = %v, want null", s)
	}
	s := stringsToSet(ctx, []string{"a", "b"}, &diags)
	if got := setToStrings(ctx, s, &diags); !reflect.DeepEqual(got, []string{"a", "b"}) {
		t.Errorf("round trip = %q", got)
	}
	if got := setToStrings(ctx, types.SetUnknown(types.StringType), &diags); got != nil {
		t.Errorf("setToStrings(unknown) = %q, want nil", got)
	}
	empty := types.SetValueMust(types.StringType, []attr.Value{})
	null := types.SetNull(types.StringType)
	if got := refreshSet(ctx, null, nil, &diags); !got.IsNull() {
		t.Errorf("refreshSet(null, nil) = %v, want null", got)
	}
	if got := refreshSet(ctx, empty, nil, &diags); got.IsNull() || len(got.Elements()) != 0 {
		t.Errorf("refreshSet([], nil) = %v, want []", got)
	}
	if got := refreshSet(ctx, null, []string{"a"}, &diags); !got.Equal(stringsToSet(ctx, []string{"a"}, &diags)) {
		t.Errorf("refreshSet(null, [a]) = %v, want [a]", got)
	}
	if diags.HasError() {
		t.Fatal(diags)
	}
}

func TestResponderRoundTrip(t *testing.T) {
	ctx := context.Background()
	var diags diag.Diagnostics
	if r := responderFromObject(ctx, types.ObjectNull(responderAttrTypes), &diags); r.Active {
		t.Error("a null block must be an inactive responder")
	}
	if obj := responderObject(ctx, kasapi.Responder{}, types.ObjectNull(responderAttrTypes), &diags); !obj.IsNull() {
		t.Error("an inactive responder must be a null block")
	}

	configured := types.ObjectValueMust(responderAttrTypes, map[string]attr.Value{
		"text": types.StringValue("away"), "content_type": types.StringValue("text"), "display_name": types.StringNull(),
		"start": types.StringValue("2026-12-24T00:00:00+01:00"), "end": types.StringNull(),
	})
	r := responderFromObject(ctx, configured, &diags)
	want := time.Date(2026, 12, 23, 23, 0, 0, 0, time.UTC)
	if !r.Active || r.Text != "away" || !r.Start.Equal(want) || !r.End.IsZero() {
		t.Errorf("responderFromObject = %+v", r)
	}
	// KAS reports the instant in another zone; the configured spelling stays.
	r.Start = want
	if back := responderObject(ctx, r, configured, &diags); !back.Equal(configured) {
		t.Errorf("responderObject = %v, want %v", back, configured)
	}

	bad := types.ObjectValueMust(responderAttrTypes, map[string]attr.Value{
		"text": types.StringValue("away"), "content_type": types.StringValue("text"), "display_name": types.StringNull(),
		"start": types.StringValue("tomorrow"), "end": types.StringNull(),
	})
	var badDiags diag.Diagnostics
	responderFromObject(ctx, bad, &badDiags)
	if !badDiags.HasError() {
		t.Error("an invalid timestamp must be reported")
	}
	if diags.HasError() {
		t.Fatal(diags)
	}
}

func TestSaveCreated(t *testing.T) {
	ctx := context.Background()
	var sr resource.SchemaResponse
	(&dnsRecordResource{}).Schema(ctx, resource.SchemaRequest{}, &sr)
	state := tfsdk.State{Schema: sr.Schema, Raw: tftypes.NewValue(sr.Schema.Type().TerraformType(ctx), nil)}

	m := dnsRecordModel{
		ID: types.StringValue("101"), Zone: types.StringValue("example.com"), Name: types.StringValue("www"),
		Type: types.StringValue("A"), Data: types.StringValue("203.0.113.10"), Aux: types.Int64Unknown(),
	}
	if diags := saveCreated(ctx, &state, &m); diags.HasError() {
		t.Fatal(diags)
	}
	if !state.Raw.IsFullyKnown() {
		t.Fatal("state holds unknown values")
	}
	var got dnsRecordModel
	if diags := state.Get(ctx, &got); diags.HasError() {
		t.Fatal(diags)
	}
	if got.ID.ValueString() != "101" || got.Data.ValueString() != "203.0.113.10" || !got.Aux.IsNull() {
		t.Errorf("saved state = %+v; want id and data kept, unknown aux as null", got)
	}
}

func TestSplitSubdomain(t *testing.T) {
	domains := []string{"example.com", "example.co.uk", "shop.example.com", "Example.org"}
	tests := []struct {
		fqdn, name, domain string
		ok                 bool
	}{
		{"blog.example.com", "blog", "example.com", true},
		{"a.b.example.com", "a.b", "example.com", true},
		{"blog.example.co.uk", "blog", "example.co.uk", true},
		// The longest matching domain wins.
		{"eu.shop.example.com", "eu", "shop.example.com", true},
		{"WWW.EXAMPLE.ORG", "WWW", "EXAMPLE.ORG", true},
		{"example.com", "", "", false},
		{"blog.example.net", "", "", false},
		{"blogexample.com", "", "", false},
	}
	for _, tt := range tests {
		name, domain, ok := splitSubdomain(tt.fqdn, domains)
		if name != tt.name || domain != tt.domain || ok != tt.ok {
			t.Errorf("splitSubdomain(%q) = %q, %q, %t; want %q, %q, %t", tt.fqdn, name, domain, ok, tt.name, tt.domain, tt.ok)
		}
	}
}
