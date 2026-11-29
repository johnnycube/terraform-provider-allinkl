// Copyright (c) 2026 Johannes Küber
// SPDX-License-Identifier: MPL-2.0
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, You can obtain one at https://mozilla.org/MPL/2.0/.

package provider

import (
	"fmt"
	"regexp"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

// A Create that fails after KAS created the object must leave the object in
// the state, tainted, so that the next apply replaces it instead of creating
// a second one next to an orphan. Each case fails one follow-up call of
// Create through the fake backend.

// injectedFault is a fault code kasapi neither knows nor retries.
const injectedFault = "injected_test_fault"

func TestAccPartialCreate(t *testing.T) {
	tests := []struct {
		name, kind, action, address, config, wantErr string
	}{
		{"dns_record", "dns", "get_dns_settings", "allinkl_dns_record.www", `
resource "allinkl_dns_record" "www" {
  zone = "example.com"
  name = "www"
  type = "A"
  data = "203.0.113.10"
}`, "Failed to read DNS record after creation"},
		{"ftp_user", "ftp", "get_ftpusers", "allinkl_ftp_user.logs", `
resource "allinkl_ftp_user" "logs" {
  comment  = "log reader"
  password = "first-Passw0rd"
}`, "Failed to read FTP user after creation"},
		{"database", "databases", "get_databases", "allinkl_database.shop", `
resource "allinkl_database" "shop" {
  comment  = "shop"
  password = "first-Passw0rd"
}`, "Failed to read database after creation"},
		{"cronjob", "cronjobs", "get_cronjobs", "allinkl_cronjob.nightly", `
resource "allinkl_cronjob" "nightly" {
  comment = "nightly import"
  url     = "example.com/cron.php"
}`, "Failed to read cronjob after creation"},
		{"ddns_user", "ddns", "get_ddnsusers", "allinkl_ddns_user.home", `
resource "allinkl_ddns_user" "home" {
  zone      = "example.com"
  label     = "home"
  comment   = "at home"
  password  = "first-Passw0rd"
  target_ip = "203.0.113.4"
}`, "Failed to read DDNS user after creation"},
		{"subdomain", "subdomains", "update_subdomain", "allinkl_subdomain.blog", `
resource "allinkl_subdomain" "blog" {
  name   = "blog"
  domain = "example.com"
  path   = "/blog/"
  active = false
}`, "Failed to deactivate subdomain"},
		{"mail_account", "accounts", "update_mailaccount", "allinkl_mail_account.info", `
resource "allinkl_mail_account" "info" {
  local_part        = "info"
  domain            = "example.com"
  password          = "first-Passw0rd"
  webmail_autologin = false
}`, "Failed to set webmail autologin"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			backend := startFakeKAS(t)
			config := testAccProviderConfig + tt.config
			resource.Test(t, resource.TestCase{
				ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
				Steps: []resource.TestStep{
					{
						PreConfig:   func() { backend.FailNext(tt.action, injectedFault) },
						Config:      config,
						ExpectError: regexp.MustCompile(tt.wantErr),
					},
					// The object KAS created is in the state, tainted: the
					// next plan replaces it and the backend ends with one.
					{
						Config: config,
						ConfigPlanChecks: resource.ConfigPlanChecks{
							PreApply: []plancheck.PlanCheck{
								plancheck.ExpectResourceAction(tt.address, plancheck.ResourceActionReplace),
							},
						},
						Check: resource.ComposeAggregateTestCheckFunc(
							resource.TestCheckResourceAttrSet(tt.address, "id"),
							checkCount(backend, tt.kind, 1),
						),
					},
				},
				CheckDestroy: checkCount(backend, tt.kind, 0),
			})
		})
	}
}

// TestAccOutOfBandDeletion deletes objects in the backend behind the
// provider's back: the refresh drops them from the state and the plan
// recreates them.
func TestAccOutOfBandDeletion(t *testing.T) {
	tests := []struct {
		name, kind, address, config string
	}{
		{"dns_record", "dns", "allinkl_dns_record.www", `
resource "allinkl_dns_record" "www" {
  zone = "example.com"
  name = "www"
  type = "A"
  data = "203.0.113.10"
}`},
		{"ftp_user", "ftp", "allinkl_ftp_user.logs", `
resource "allinkl_ftp_user" "logs" {
  comment  = "log reader"
  password = "first-Passw0rd"
}`},
		{"mail_account", "accounts", "allinkl_mail_account.info", `
resource "allinkl_mail_account" "info" {
  local_part = "info"
  domain     = "example.com"
  password   = "first-Passw0rd"
}`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			backend := startFakeKAS(t)
			config := testAccProviderConfig + tt.config
			resource.Test(t, resource.TestCase{
				ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
				Steps: []resource.TestStep{
					{
						Config: config,
						Check: func(s *terraform.State) error {
							rs, ok := s.RootModule().Resources[tt.address]
							if !ok {
								return fmt.Errorf("%s not in state", tt.address)
							}
							if !backend.Remove(tt.kind, rs.Primary.ID) {
								return fmt.Errorf("%s %s not in the backend", tt.kind, rs.Primary.ID)
							}
							return nil
						},
						ExpectNonEmptyPlan: true,
					},
					{
						Config: config,
						ConfigPlanChecks: resource.ConfigPlanChecks{
							PreApply: []plancheck.PlanCheck{
								plancheck.ExpectResourceAction(tt.address, plancheck.ResourceActionCreate),
							},
						},
						Check: checkCount(backend, tt.kind, 1),
					},
				},
				CheckDestroy: checkCount(backend, tt.kind, 0),
			})
		})
	}
}

// TestAccDNSRecord_zoneNotFound fails a refresh with zone_not_found: the
// plan errors with a hint at the account, and the record stays in state —
// a wrong account or zone must not make Terraform forget the zone's records.
func TestAccDNSRecord_zoneNotFound(t *testing.T) {
	backend := startFakeKAS(t)
	config := testAccProviderConfig + `
resource "allinkl_dns_record" "www" {
  zone = "example.com"
  name = "www"
  type = "A"
  data = "203.0.113.10"
}`
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{Config: config},
			{
				PreConfig:   func() { backend.FailNext("get_dns_settings", "zone_not_found") },
				Config:      config,
				PlanOnly:    true,
				ExpectError: regexp.MustCompile(`DNS zone not found`),
			},
			// The record is still in state and unchanged: an empty plan.
			{
				Config: config,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("allinkl_dns_record.www", plancheck.ResourceActionNoop),
					},
				},
				Check: checkCount(backend, "dns", 1),
			},
		},
		CheckDestroy: checkCount(backend, "dns", 0),
	})
}
