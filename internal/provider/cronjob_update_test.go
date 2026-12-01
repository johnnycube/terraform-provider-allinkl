// Copyright (c) 2026 Johannes Küber
// SPDX-License-Identifier: MPL-2.0
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, You can obtain one at https://mozilla.org/MPL/2.0/.

package provider

import (
	"testing"

	"github.com/johnnycube/kasapi"
)

// TestCronjobUpdate pins the wire format kasapi v0.7 sent for a full cronjob
// update: user and password only as a pair, mail settings only when set.
func TestCronjobUpdate(t *testing.T) {
	j := kasapi.Cronjob{
		ID: "1", Comment: "nightly", Protocol: "https", URL: "example.com/cron.php",
		Minute: "0", Hour: "3", DayOfMonth: "*", Month: "*", DayOfWeek: "*", Active: true,
	}

	u, pw := cronjobUpdate(j, "")
	if u.HTTPUser != nil || pw != "" {
		t.Errorf("no user, no password: HTTPUser %v, password %q", u.HTTPUser, pw)
	}
	if u.MailAddress != nil || u.MailCondition != nil || u.MailSubject != nil {
		t.Error("empty mail settings must not be sent")
	}
	if u.Comment == nil || *u.Comment != "nightly" || u.Active == nil || !*u.Active || u.Hour == nil || *u.Hour != "3" {
		t.Errorf("schedule and settings must all be sent: %+v", u)
	}

	// A stored password without a user is not sent: kasapi v1 rejects it,
	// and v0.7 dropped it the same way.
	if u, pw = cronjobUpdate(j, "secret"); u.HTTPUser != nil || pw != "" {
		t.Errorf("password without user: HTTPUser %v, password %q", u.HTTPUser, pw)
	}

	j.HTTPUser, j.MailAddress, j.MailCondition, j.MailSubject = "bot", "ops@example.com", "OK", "comment"
	if u, pw = cronjobUpdate(j, "secret"); u.HTTPUser == nil || *u.HTTPUser != "bot" || pw != "secret" {
		t.Errorf("user and password go together: HTTPUser %v, password %q", u.HTTPUser, pw)
	}
	if u.MailAddress == nil || *u.MailAddress != "ops@example.com" || u.MailCondition == nil || u.MailSubject == nil {
		t.Errorf("set mail settings must be sent: %+v", u)
	}

	// A user without a password would clear the stored password.
	if u, pw = cronjobUpdate(j, ""); u.HTTPUser != nil || pw != "" {
		t.Errorf("user without password: HTTPUser %v, password %q", u.HTTPUser, pw)
	}
}
