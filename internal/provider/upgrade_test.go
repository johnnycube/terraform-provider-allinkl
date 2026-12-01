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
	"os"
	"reflect"
	"testing"

	fwresource "github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
)

// upgrade runs an upgrader on prior and returns the decoded result.
func upgrade(t *testing.T, fn func(context.Context, fwresource.UpgradeStateRequest, *fwresource.UpgradeStateResponse), prior string) map[string]any {
	t.Helper()
	var resp fwresource.UpgradeStateResponse
	fn(context.Background(), fwresource.UpgradeStateRequest{RawState: &tfprotov6.RawState{JSON: []byte(prior)}}, &resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("upgrade failed: %v", resp.Diagnostics)
	}
	var got map[string]any
	if err := json.Unmarshal(resp.DynamicValue.JSON, &got); err != nil {
		t.Fatal(err)
	}
	return got
}

func TestUpgradeMailAccountV1(t *testing.T) {
	prior := `{"id":"m1000000","local_part":"info","domain":"example.com","password":null,` +
		`"password_wo":null,"password_wo_version":null,"copy_addresses":["b@example.org","a@example.org"],` +
		`"sender_aliases":null,"address":"info@example.com","state":"active","allowed_clients":["webmail"],` +
		`"webmail_autologin":true,"responder":null,` +
		`"filters":["greyl","spamc_move:move=Junk","content:forward=a@example.org","content:delete"],"spam_filters":[]}`
	got := upgrade(t, upgradeMailAccountV1, prior)
	want := []any{
		map[string]any{"name": "greyl", "action": nil, "target": nil},
		map[string]any{"name": "spamc_move", "action": "move", "target": "Junk"},
		map[string]any{"name": "content", "action": "forward", "target": "a@example.org"},
		map[string]any{"name": "content", "action": "delete", "target": nil},
	}
	if !reflect.DeepEqual(got["filters"], want) {
		t.Errorf("filters = %v, want %v", got["filters"], want)
	}
	if !reflect.DeepEqual(got["copy_addresses"], []any{"b@example.org", "a@example.org"}) || got["id"] != "m1000000" {
		t.Errorf("other attributes changed: %v", got)
	}

	got = upgrade(t, upgradeMailAccountV1, `{"id":"m1","filters":null}`)
	if v, ok := got["filters"]; !ok || v != nil {
		t.Errorf("null filters = %v (present %t), want null", v, ok)
	}

	for _, raw := range []*tfprotov6.RawState{nil, {JSON: []byte("[]")}, {JSON: []byte(`{"filters":[1]}`)}} {
		var r fwresource.UpgradeStateResponse
		upgradeMailAccountV1(context.Background(), fwresource.UpgradeStateRequest{RawState: raw}, &r)
		if !r.Diagnostics.HasError() {
			t.Errorf("no error for prior state %v", raw)
		}
	}
}

// Version 0 state also carries filter strings; both steps apply.
func TestUpgradeMailAccountV0Filters(t *testing.T) {
	got := upgrade(t, upgradeMailAccountV0, `{"id":"m1","password":"first-Passw0rd","filters":["spamc_move:move=Junk"]}`)
	if got["password"] != nil {
		t.Errorf("password = %v, want null", got["password"])
	}
	want := []any{map[string]any{"name": "spamc_move", "action": "move", "target": "Junk"}}
	if !reflect.DeepEqual(got["filters"], want) {
		t.Errorf("filters = %v, want %v", got["filters"], want)
	}
}

func TestPassThroughUpgrader(t *testing.T) {
	prior := `{"id":"sales@example.com","local_part":"sales","domain":"example.com","targets":["b@example.org","a@example.org"]}`
	got := upgrade(t, passThroughUpgrader, prior)
	var want map[string]any
	if err := json.Unmarshal([]byte(prior), &want); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("state = %v, want %v", got, want)
	}
	var r fwresource.UpgradeStateResponse
	passThroughUpgrader(context.Background(), fwresource.UpgradeStateRequest{}, &r)
	if !r.Diagnostics.HasError() {
		t.Error("no error for missing prior state")
	}
}

// State written by 0.5.1 holds lists and filter strings. After the upgrade
// the rewritten configuration plans nothing, and the provider sends nothing.
func TestAccSchema_upgradeFrom05(t *testing.T) {
	backend := startFakeKAS(t)
	// The released provider and this build must share one source address.
	t.Setenv("TF_ACC_PROVIDER_NAMESPACE", "johnnycube")
	host := os.Getenv("TF_ACC_PROVIDER_HOST")
	if host == "" {
		host = "registry.terraform.io"
	}

	common := `
resource "allinkl_mail_forward" "sales" {
  local_part = "sales"
  domain     = "example.com"
  targets    = ["bob@example.org", "alice@example.org"]
}

resource "allinkl_database" "shop" {
  comment       = "shop"
  password      = "first-Passw0rd"
  allowed_hosts = ["203.0.113.7", "203.0.113.0/24"]
}
`
	old := testAccProviderConfig + common + `
resource "allinkl_mail_account" "info" {
  local_part      = "info"
  domain          = "example.com"
  password        = "first-Passw0rd"
  copy_addresses  = ["b@example.org", "a@example.org"]
  allowed_clients = ["webmail"]
  filters         = ["greyl", "spamc_move:move=Junk"]
}`
	current := testAccProviderConfig + common + `
resource "allinkl_mail_account" "info" {
  local_part      = "info"
  domain          = "example.com"
  password        = "first-Passw0rd"
  copy_addresses  = ["b@example.org", "a@example.org"]
  allowed_clients = ["webmail"]
  filters = [
    { name = "greyl" },
    { name = "spamc_move", action = "move", target = "Junk" },
  ]
}`

	resource.Test(t, resource.TestCase{
		Steps: []resource.TestStep{
			{
				ExternalProviders: map[string]resource.ExternalProvider{
					"allinkl": {Source: host + "/johnnycube/allinkl", VersionConstraint: "0.5.1"},
				},
				Config: old,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("allinkl_mail_account.info", "filters.1", "spamc_move:move=Junk"),
					resource.TestCheckResourceAttr("allinkl_mail_forward.sales", "targets.0", "bob@example.org"),
				),
			},
			{
				ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
				Config:                   current,
				ConfigPlanChecks:         resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()}},
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckTypeSetElemNestedAttrs("allinkl_mail_account.info", "filters.*",
						map[string]string{"name": "spamc_move", "action": "move", "target": "Junk"}),
					resource.TestCheckTypeSetElemAttr("allinkl_mail_forward.sales", "targets.*", "alice@example.org"),
					resource.TestCheckTypeSetElemAttr("allinkl_database.shop", "allowed_hosts.*", "203.0.113.0/24"),
					checkCount(backend, "accounts", 1),
					checkCount(backend, "forwards", 1),
					checkCount(backend, "databases", 1),
				),
			},
		},
	})
}
