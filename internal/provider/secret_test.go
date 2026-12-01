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
	"github.com/hashicorp/terraform-plugin-testing/tfversion"
)

// importBlockStep imports name with an import block under config, the
// configuration a user writes for the existing object, and expects an empty
// plan: nothing the import reads back may differ from the configuration.
// An empty id imports by the resource id.
func importBlockStep(name, config, id string) resource.TestStep {
	return resource.TestStep{
		ResourceName:     name,
		ImportState:      true,
		ImportStateKind:  resource.ImportBlockWithID,
		ImportStateId:    id,
		Config:           config,
		ImportPlanChecks: resource.ImportPlanChecks{PreApply: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()}},
	}
}

// secretCase describes one resource with a write-only credential.
type secretCase struct {
	resource string // e.g. "allinkl_ftp_user.logs"
	attr     string // e.g. "password"
	// config renders the resource; secret is the credential's HCL lines.
	config func(secret string) string
	kind   string // backend kind for checkCount
}

func secretCases() []secretCase {
	return []secretCase{
		{"allinkl_ftp_user.logs", "password", func(secret string) string {
			return testAccProviderConfig + `
resource "allinkl_ftp_user" "logs" {
  path    = "/logs/"
  comment = "log reader"
` + secret + `}`
		}, "ftp"},
		{"allinkl_database.shop", "password", func(secret string) string {
			return testAccProviderConfig + `
resource "allinkl_database" "shop" {
  comment = "shop"
` + secret + `}`
		}, "databases"},
		{"allinkl_ddns_user.home", "password", func(secret string) string {
			return testAccProviderConfig + `
resource "allinkl_ddns_user" "home" {
  zone      = "example.com"
  label     = "home"
  comment   = "at home"
  target_ip = "203.0.113.4"
` + secret + `}`
		}, "ddns"},
		{"allinkl_cronjob.nightly", "http_password", func(secret string) string {
			return testAccProviderConfig + `
resource "allinkl_cronjob" "nightly" {
  comment   = "nightly import"
  url       = "example.com/cron.php"
  http_user = "cron"
` + secret + `}`
		}, "cronjobs"},
	}
}

// TestAccWriteOnlySecrets creates each resource with the write-only form,
// rotates it with the version, and imports it without a credential.
func TestAccWriteOnlySecrets(t *testing.T) {
	for _, tc := range secretCases() {
		t.Run(tc.resource, func(t *testing.T) {
			backend := startFakeKAS(t)
			wo := func(value string, version int) string {
				return fmt.Sprintf("  %s_wo = %q\n  %s_wo_version = %d\n", tc.attr, value, tc.attr, version)
			}
			resource.Test(t, resource.TestCase{
				ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
				TerraformVersionChecks:   []tfversion.TerraformVersionCheck{tfversion.SkipBelow(tfversion.Version1_11_0)},
				Steps: []resource.TestStep{
					{
						Config: tc.config(wo("first-Passw0rd", 1)),
						Check: resource.ComposeAggregateTestCheckFunc(
							checkPassword(backend, tc.resource, "first-Passw0rd"),
							resource.TestCheckNoResourceAttr(tc.resource, tc.attr),
							resource.TestCheckNoResourceAttr(tc.resource, tc.attr+"_wo"),
						),
					},
					// A new value alone is not sent.
					{
						Config:           tc.config(wo("second-Passw0rd", 1)),
						ConfigPlanChecks: resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()}},
						Check:            checkPassword(backend, tc.resource, "first-Passw0rd"),
					},
					{
						Config: tc.config(wo("second-Passw0rd", 2)),
						ConfigPlanChecks: resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{
							plancheck.ExpectResourceAction(tc.resource, plancheck.ResourceActionUpdate),
						}},
						Check: resource.ComposeAggregateTestCheckFunc(
							checkPassword(backend, tc.resource, "second-Passw0rd"),
							checkCount(backend, tc.kind, 1),
						),
					},
					// Dropping the credential keeps the one at KAS.
					{
						Config: tc.config(""),
						Check:  checkPassword(backend, tc.resource, "second-Passw0rd"),
					},
					importBlockStep(tc.resource, tc.config(""), ""),
				},
				CheckDestroy: checkCount(backend, tc.kind, 0),
			})
		})
	}
}

// TestAccSecrets_requiredOnCreate checks that the resources that need a
// credential refuse a create without one, and that both forms conflict.
func TestAccSecrets_requiredOnCreate(t *testing.T) {
	startFakeKAS(t)
	var steps []resource.TestStep
	for _, tc := range secretCases() {
		if tc.attr != "password" {
			continue
		}
		steps = append(steps,
			resource.TestStep{
				Config:      tc.config(""),
				ExpectError: regexp.MustCompile(`Missing .*password`),
			},
			resource.TestStep{
				Config:      tc.config("  password = \"first-Passw0rd\"\n  password_wo = \"first-Passw0rd\"\n"),
				ExpectError: regexp.MustCompile(`Invalid Attribute Combination`),
			},
		)
	}
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		TerraformVersionChecks:   []tfversion.TerraformVersionCheck{tfversion.SkipBelow(tfversion.Version1_11_0)},
		Steps:                    steps,
	})
}

func TestAccTLSCertificate_writeOnlyKey(t *testing.T) {
	backend := startFakeKAS(t)
	backend.SeedDomain("www.example.com", "/")
	cert, key := testCert(t, "www.example.com")
	cert2, key2 := testCert(t, "www.example.com")
	config := func(cert, secret string) string {
		return testAccProviderConfig + fmt.Sprintf(`
resource "allinkl_tls_certificate" "main" {
  host        = "www.example.com"
  certificate = %s
%s}`, heredoc(cert), secret)
	}
	wo := func(key string, version int) string {
		return fmt.Sprintf("  private_key_wo = %s\n  private_key_wo_version = %d\n", heredoc(key), version)
	}
	installed := func(wantCert, wantKey string) resource.TestCheckFunc {
		return func(_ *terraform.State) error {
			crt, k, _ := backend.HostTLS("www.example.com")
			if !samePEM(crt, wantCert) || !samePEM(k, wantKey) {
				return fmt.Errorf("backend holds a different certificate or key")
			}
			return nil
		}
	}
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		TerraformVersionChecks:   []tfversion.TerraformVersionCheck{tfversion.SkipBelow(tfversion.Version1_11_0)},
		Steps: []resource.TestStep{
			{
				Config:      config(cert, ""),
				ExpectError: regexp.MustCompile(`Missing private key`),
			},
			{
				Config: config(cert, wo(key, 1)),
				Check: resource.ComposeAggregateTestCheckFunc(
					installed(cert, key),
					resource.TestCheckNoResourceAttr("allinkl_tls_certificate.main", "private_key"),
				),
			},
			// Renewal: the new certificate takes the configured key along.
			{
				Config: config(cert2, wo(key2, 1)),
				Check:  installed(cert2, key2),
			},
			importBlockStep("allinkl_tls_certificate.main", config(cert2, ""), "www.example.com"),
			// Without a key, a new certificate cannot be installed.
			{
				Config:      config(cert, ""),
				ExpectError: regexp.MustCompile(`Missing private key`),
			},
		},
	})
}
