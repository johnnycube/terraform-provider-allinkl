---
title: Why terraform plan is slow at all-inkl.com
linkTitle: Flood protection
weight: 120
description: The KAS API of all-inkl.com demands a pause after every call, and a plan makes one call per record. Why parallelism does not help, and what does.
---

A plan with the allinkl provider takes minutes for a large zone, because the KAS API demands a pause after every call
and Terraform reads every record with a call of its own. The API names the length of the pause in each answer. The
provider waits it out and sends one request at a time.

## Count the calls

| Operation | Calls |
|---|---|
| refresh a DNS record, mailbox, forward, database, FTP login, cronjob or dynamic DNS login | 1 |
| refresh a subdomain or the settings of a domain | 1 |
| refresh a certificate | 1 on a domain, 2 on a subdomain |
| read a whole zone with {{< name allinkl_dns_records >}} | 1 |
| create a DNS record | 2 |
| change a DNS record | 2 |
| delete a DNS record | 1 |
| create a mailbox | 3 or more |
| create or change a subdomain | 2, and 3 to create one that is not active |
| adopt the settings of a domain | 3 |
| change the settings of a domain | 2 |
| install or change a certificate | 2 on a domain, 3 on a subdomain |

Every plan logs in once, and the pause after the login is two seconds. `tofu apply` without a saved plan plans first and
then logs in a second time for the changes.

Measured against a simulated API with a pause of one second, a plan of 20 records took 21 seconds. Your pause can be
another one, since KAS decides it.

## Parallelism does not help

Terraform works on ten resources at a time, and `-parallelism` changes that number. With this provider all of them wait
for the same queue, so leave it at the default.

## Make a plan shorter

Save the plan. `tofu plan -out=change.tfplan` and `tofu apply change.tfplan` read everything once. A plan followed by a
plain `tofu apply` reads it twice.

Skip the refresh when you know that nobody changed anything in the panel: `tofu plan -refresh=false` compares with
the state only and made no call in the same test.

For one urgent record, name the target:

```sh
tofu apply -target='allinkl_dns_record.this["www"]'
```

Split the configuration if it keeps growing. Zones that change on different days can live in directories with a state of
their own. Then a change to one zone does not read the others.

## Two runs, one account

A run knows only its own pause. If a second run, kascli or external-dns works on the same account at the same time, some
calls come too early and KAS answers `flood_protection`. The provider repeats such a call up to three times, after two,
four and six more seconds, and then gives up with
[an error](/docs/troubleshooting#kasapi-flood_protection).

In a test with two plans of 20 records at once, both finished and some calls had to be repeated. For longer runs, start
one after the other. A state lock does that for runs on the same state. For different states, let the CI system run one
job at a time for the account.

Two `provider` blocks with the same login count as two programs, too. Use one block.
