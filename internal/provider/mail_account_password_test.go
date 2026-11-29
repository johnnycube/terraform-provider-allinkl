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
	"os"
	"regexp"
	"testing"

	fwresource "github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/hashicorp/terraform-plugin-testing/tfversion"

	"github.com/johnnycube/terraform-provider-allinkl/internal/fakekas"
)

// kasPassword checks the password the fake KAS holds for the only mailbox.
func kasPassword(backend *fakekas.Backend, want string) resource.TestCheckFunc {
	return func(_ *terraform.State) error {
		if got := backend.PasswordOf(backend.FirstAccountLogin()); got != want {
			return fmt.Errorf("KAS has password %q, want %q", got, want)
		}
		return nil
	}
}

func mailAccountWO(password string, version int) string {
	return testAccProviderConfig + fmt.Sprintf(`
resource "allinkl_mail_account" "info" {
  local_part          = "info"
  domain              = "example.com"
  password_wo         = %q
  password_wo_version = %d
}`, password, version)
}

func TestAccMailAccount_passwordWO(t *testing.T) {
	backend := startFakeKAS(t)

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		TerraformVersionChecks:   []tfversion.TerraformVersionCheck{tfversion.SkipBelow(tfversion.Version1_11_0)},
		Steps: []resource.TestStep{
			{
				Config: mailAccountWO("first-Passw0rd", 1),
				Check: resource.ComposeAggregateTestCheckFunc(
					kasPassword(backend, "first-Passw0rd"),
					resource.TestCheckNoResourceAttr("allinkl_mail_account.info", "password"),
					resource.TestCheckNoResourceAttr("allinkl_mail_account.info", "password_wo"),
					resource.TestCheckResourceAttr("allinkl_mail_account.info", "password_wo_version", "1"),
				),
			},
			// A new value without a version bump is not detected.
			{
				Config:           mailAccountWO("ignored-Passw0rd", 1),
				ConfigPlanChecks: resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()}},
				Check:            kasPassword(backend, "first-Passw0rd"),
			},
			// The version bump rotates in place.
			{
				Config: mailAccountWO("second-Passw0rd", 2),
				ConfigPlanChecks: resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{
					plancheck.ExpectResourceAction("allinkl_mail_account.info", plancheck.ResourceActionUpdate),
				}},
				Check: resource.ComposeAggregateTestCheckFunc(
					kasPassword(backend, "second-Passw0rd"),
					resource.TestCheckResourceAttr("allinkl_mail_account.info", "password_wo_version", "2"),
				),
			},
		},
	})
}

func TestAccMailAccount_passwordRequiredOnCreate(t *testing.T) {
	startFakeKAS(t)

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccProviderConfig + `
resource "allinkl_mail_account" "info" {
  local_part = "info"
  domain     = "example.com"
}`,
				ExpectError: regexp.MustCompile(`Missing mailbox password`),
			},
			{
				Config: testAccProviderConfig + `
resource "allinkl_mail_account" "info" {
  local_part          = "info"
  domain              = "example.com"
  password            = "first-Passw0rd"
  password_wo_version = 1
}`,
				ExpectError: regexp.MustCompile(`password_wo`),
			},
		},
	})
}

// An adopted mailbox without a password in the configuration keeps its KAS
// password, also through updates of other attributes.
func TestAccMailAccount_importWithoutPassword(t *testing.T) {
	backend := startFakeKAS(t)
	login := backend.SeedMailAccount("info", "example.com")
	backend.SetMailPassword(login, "kept-Passw0rd")

	config := func(copies string) string {
		return testAccProviderConfig + fmt.Sprintf(`
import {
  to = allinkl_mail_account.info
  id = %q
}

resource "allinkl_mail_account" "info" {
  local_part     = "info"
  domain         = "example.com"
  copy_addresses = [%s]
}`, login, copies)
	}

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		TerraformVersionChecks:   []tfversion.TerraformVersionCheck{tfversion.SkipBelow(tfversion.Version1_5_0)},
		Steps: []resource.TestStep{
			{
				Config: config(`"archive@example.org"`),
				Check: resource.ComposeAggregateTestCheckFunc(
					kasPassword(backend, "kept-Passw0rd"),
					resource.TestCheckResourceAttr("allinkl_mail_account.info", "id", login),
					resource.TestCheckResourceAttr("allinkl_mail_account.info", "copy_addresses.#", "1"),
					resource.TestCheckNoResourceAttr("allinkl_mail_account.info", "password"),
				),
			},
			{
				Config:           config(`"archive@example.org"`),
				ConfigPlanChecks: resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()}},
				Check:            kasPassword(backend, "kept-Passw0rd"),
			},
		},
	})
}

// State written by 0.3.x carries the password; the upgrade drops it without
// touching the KAS password.
func TestAccMailAccount_upgradeFrom03(t *testing.T) {
	backend := startFakeKAS(t)
	// The released provider and this build must share one source address.
	t.Setenv("TF_ACC_PROVIDER_NAMESPACE", "johnnycube")
	host := os.Getenv("TF_ACC_PROVIDER_HOST")
	if host == "" {
		host = "registry.terraform.io"
	}

	legacy := testAccProviderConfig + `
resource "allinkl_mail_account" "info" {
  local_part = "info"
  domain     = "example.com"
  password   = "first-Passw0rd"
}`
	unmanaged := testAccProviderConfig + `
resource "allinkl_mail_account" "info" {
  local_part = "info"
  domain     = "example.com"
}`

	resource.Test(t, resource.TestCase{
		Steps: []resource.TestStep{
			{
				ExternalProviders: map[string]resource.ExternalProvider{
					"allinkl": {Source: host + "/johnnycube/allinkl", VersionConstraint: "0.3.4"},
				},
				Config: legacy,
				Check: resource.ComposeAggregateTestCheckFunc(
					kasPassword(backend, "first-Passw0rd"),
					resource.TestCheckResourceAttr("allinkl_mail_account.info", "password", "first-Passw0rd"),
				),
			},
			{
				ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
				Config:                   unmanaged,
				ConfigPlanChecks:         resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()}},
				Check: resource.ComposeAggregateTestCheckFunc(
					kasPassword(backend, "first-Passw0rd"),
					resource.TestCheckNoResourceAttr("allinkl_mail_account.info", "password"),
				),
			},
			// A legacy password comes back with one in-place update.
			{
				ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
				Config:                   legacy,
				ConfigPlanChecks: resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{
					plancheck.ExpectResourceAction("allinkl_mail_account.info", plancheck.ResourceActionUpdate),
				}},
				Check: resource.ComposeAggregateTestCheckFunc(
					kasPassword(backend, "first-Passw0rd"),
					resource.TestCheckResourceAttr("allinkl_mail_account.info", "password", "first-Passw0rd"),
				),
			},
		},
	})
}

func TestUpgradeMailAccountV0(t *testing.T) {
	prior := `{"id":"m1000000","local_part":"info","domain":"example.com","password":"first-Passw0rd",` +
		`"copy_addresses":null,"sender_aliases":null,"address":"info@example.com","state":"active",` +
		`"allowed_clients":null,"webmail_autologin":true,"responder":null,"filters":null,"spam_filters":[]}`
	var resp fwresource.UpgradeStateResponse
	upgradeMailAccountV0(context.Background(), fwresource.UpgradeStateRequest{
		RawState: &tfprotov6.RawState{JSON: []byte(prior)},
	}, &resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("upgrade failed: %v", resp.Diagnostics)
	}
	var got map[string]any
	if err := json.Unmarshal(resp.DynamicValue.JSON, &got); err != nil {
		t.Fatal(err)
	}
	for _, k := range []string{"password", "password_wo", "password_wo_version"} {
		if v, ok := got[k]; !ok || v != nil {
			t.Errorf("%s = %v (present %t), want null", k, v, ok)
		}
	}
	if got["id"] != "m1000000" || got["address"] != "info@example.com" {
		t.Errorf("other attributes changed: %v", got)
	}

	for _, raw := range []*tfprotov6.RawState{nil, {JSON: []byte("[]")}} {
		var r fwresource.UpgradeStateResponse
		upgradeMailAccountV0(context.Background(), fwresource.UpgradeStateRequest{RawState: raw}, &r)
		if !r.Diagnostics.HasError() {
			t.Errorf("no error for prior state %v", raw)
		}
	}
}
