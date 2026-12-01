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

func TestAccDNSRecord_lifecycle(t *testing.T) {
	backend := startFakeKAS(t)

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			// Create
			{
				Config: testAccProviderConfig + `
resource "allinkl_dns_record" "www" {
  zone = "example.com"
  name = "www"
  type = "A"
  data = "203.0.113.10"
}`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttrSet("allinkl_dns_record.www", "id"),
					resource.TestCheckResourceAttr("allinkl_dns_record.www", "name", "www"),
					resource.TestCheckResourceAttr("allinkl_dns_record.www", "type", "A"),
					resource.TestCheckResourceAttr("allinkl_dns_record.www", "data", "203.0.113.10"),
					resource.TestCheckResourceAttr("allinkl_dns_record.www", "aux", "0"),
				),
			},
			// In-place update of data
			{
				Config: testAccProviderConfig + `
resource "allinkl_dns_record" "www" {
  zone = "example.com"
  name = "www"
  type = "A"
  data = "203.0.113.20"
}`,
				Check: resource.TestCheckResourceAttr("allinkl_dns_record.www", "data", "203.0.113.20"),
			},
			// Changing the type must force a replacement (new id)
			{
				Config: testAccProviderConfig + `
resource "allinkl_dns_record" "www" {
  zone = "example.com"
  name = "www"
  type = "TXT"
  data = "v=spf1 -all"
}`,
				Check: resource.TestCheckResourceAttr("allinkl_dns_record.www", "type", "TXT"),
			},
			// Import round-trip
			{
				ResourceName:      "allinkl_dns_record.www",
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateIdFunc: func(s *terraform.State) (string, error) {
					rs, ok := s.RootModule().Resources["allinkl_dns_record.www"]
					if !ok {
						return "", fmt.Errorf("resource not found in state")
					}
					return "example.com/" + rs.Primary.ID, nil
				},
			},
			func() resource.TestStep {
				step := importBlockStep("allinkl_dns_record.www", "", "")
				step.ImportStateIdFunc = func(s *terraform.State) (string, error) {
					return "example.com/" + s.RootModule().Resources["allinkl_dns_record.www"].Primary.ID, nil
				}
				return step
			}(),
		},
		CheckDestroy: func(_ *terraform.State) error {
			if n := backend.Count("dns"); n != 0 {
				return fmt.Errorf("expected all records destroyed, %d left", n)
			}
			return nil
		},
	})
}

// TestAccDNSRecord_updateInPlace changes name, data and aux of a record and
// asserts that KAS updated it rather than Terraform replacing it.
func TestAccDNSRecord_updateInPlace(t *testing.T) {
	backend := startFakeKAS(t)
	var id string
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccProviderConfig + `
resource "allinkl_dns_record" "mx" {
  zone = "example.com"
  name = ""
  type = "MX"
  data = "mx1.example.com"
  aux  = 10
}`,
				Check: func(s *terraform.State) error {
					id = s.RootModule().Resources["allinkl_dns_record.mx"].Primary.ID
					return nil
				},
			},
			{
				Config: testAccProviderConfig + `
resource "allinkl_dns_record" "mx" {
  zone = "example.com"
  name = "mail"
  type = "MX"
  data = "mx2.example.com"
  aux  = 20
}`,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("allinkl_dns_record.mx", plancheck.ResourceActionUpdate),
					},
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					func(s *terraform.State) error {
						if got := s.RootModule().Resources["allinkl_dns_record.mx"].Primary.ID; got != id {
							return fmt.Errorf("record id changed from %s to %s", id, got)
						}
						return nil
					},
					resource.TestCheckResourceAttr("allinkl_dns_record.mx", "name", "mail"),
					resource.TestCheckResourceAttr("allinkl_dns_record.mx", "data", "mx2.example.com"),
					resource.TestCheckResourceAttr("allinkl_dns_record.mx", "aux", "20"),
					checkCount(backend, "dns", 1),
				),
			},
		},
		CheckDestroy: checkCount(backend, "dns", 0),
	})
}

// TestAccDNSRecord_normalizedData has KAS report the configured target with a
// trailing dot. The state keeps the configured spelling and the plan stays
// empty.
func TestAccDNSRecord_normalizedData(t *testing.T) {
	backend := startFakeKAS(t)
	config := testAccProviderConfig + `
resource "allinkl_dns_record" "alias" {
  zone = "example.com"
  name = "alias"
  type = "CNAME"
  data = "target.example.com"
}`
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: config,
				Check: func(s *terraform.State) error {
					id := s.RootModule().Resources["allinkl_dns_record.alias"].Primary.ID
					if !backend.SetDNSData(id, "target.example.com.") {
						return fmt.Errorf("record %s not in the backend", id)
					}
					return nil
				},
			},
			{
				Config: config,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
				Check: resource.TestCheckResourceAttr("allinkl_dns_record.alias", "data", "target.example.com"),
			},
		},
	})
}

func TestAccDNSRecord_lowercaseType(t *testing.T) {
	startFakeKAS(t)
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccProviderConfig + `
resource "allinkl_dns_record" "www" {
  zone = "example.com"
  name = "www"
  type = "a"
  data = "203.0.113.10"
}`,
				ExpectError: regexp.MustCompile("must be a DNS record type in uppercase"),
			},
		},
	})
}
