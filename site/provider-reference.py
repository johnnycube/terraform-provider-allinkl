#!/usr/bin/env python3
"""The reference of the website, made from docs/: the provider's settings, every resource and every data source.

    site/provider-reference.py --write   # after `make generate` changed docs/
    site/provider-reference.py --check   # fails when the pages and docs/ differ; shared/check.sh runs it

docs/ is what tfplugindocs writes from the schema, examples/ and templates/ for the two registries. The site needs other
front matter, its own notation for notes, no h1, and links to its guides; everything else is taken over as it is. A new
resource or data source needs an entry in RESOURCES or DATA_SOURCES, and its page follows. Pages of released versions
(versions/) are not touched.

tfplugindocs does not write defaults and limits. They are in ARGUMENTS here, and compared with the schema in
internal/provider/ in every run: one that is new, gone or different there fails.
"""

import argparse
import difflib
import pathlib
import re
import sys

SITE = pathlib.Path(__file__).resolve().parent
DOCS = SITE.parent / "docs"
PAGES = SITE / "content/docs"
SOURCE = SITE.parent / "internal/provider"
MADE = "# Made by site/provider-reference.py from {source}. Do not edit."

# What docs/ has no words for: the description for search results (80 to 160 characters), and the guide to the object.
# In this order in the menu.
RESOURCES = {
    "dns_record": (
        "Arguments and import ID of allinkl_dns_record, the Terraform resource for one DNS record in a zone at all-inkl.com: zone, name, type, data and aux.",
        "[Manage a whole DNS zone](/docs/dns-zone)",
    ),
    "mail_account": (
        "Arguments of allinkl_mail_account, the Terraform resource for a mailbox at all-inkl.com: password, spam filters, autoresponder, aliases and import ID.",
        "[Mailboxes and forwards](/docs/mail)",
    ),
    "mail_forward": (
        "Arguments and import ID of allinkl_mail_forward, the Terraform resource that forwards a mail address at all-inkl.com to one to ten others.",
        "[Mailboxes and forwards](/docs/mail)",
    ),
    "subdomain": (
        "Arguments of allinkl_subdomain, the Terraform resource for a subdomain at all-inkl.com: document root or redirect, PHP version, TLS state, import ID.",
        "[Subdomains, PHP and Let's Encrypt](/docs/subdomains)",
    ),
    "domain_settings": (
        "Arguments of allinkl_domain_settings, the Terraform resource for the path, redirect and PHP version of a domain that exists at all-inkl.com.",
        "[Subdomains, PHP and Let's Encrypt](/docs/subdomains)",
    ),
    "tls_certificate": (
        "Arguments of allinkl_tls_certificate, the Terraform resource that installs your own certificate on an all-inkl.com host, with HTTPS redirect and HSTS.",
        "[Install a TLS certificate](/docs/tls-certificates)",
    ),
    "ftp_user": (
        "Arguments and import ID of allinkl_ftp_user, the Terraform resource for an additional FTP login at all-inkl.com: directory, permissions, password.",
        "[Databases, FTP, cronjobs and dynamic DNS](/docs/databases-ftp-cronjobs)",
    ),
    "database": (
        "Arguments and import ID of allinkl_database, the Terraform resource for a MySQL database at all-inkl.com: password, comment and allowed hosts.",
        "[Databases, FTP, cronjobs and dynamic DNS](/docs/databases-ftp-cronjobs)",
    ),
    "cronjob": (
        "Arguments and import ID of allinkl_cronjob, the Terraform resource for a cronjob at all-inkl.com, which requests a URL on a schedule.",
        "[Databases, FTP, cronjobs and dynamic DNS](/docs/databases-ftp-cronjobs)",
    ),
    "ddns_user": (
        "Arguments and import ID of allinkl_ddns_user, the Terraform resource for a dynamic DNS login at all-inkl.com that a router keeps up to date.",
        "[Databases, FTP, cronjobs and dynamic DNS](/docs/databases-ftp-cronjobs)",
    ),
}
DATA_SOURCES = {
    "dns_records": (
        "Attributes of allinkl_dns_records, the Terraform data source that lists every DNS record of a zone at all-inkl.com with its ID, type, data and priority.",
        "[Manage a whole DNS zone](/docs/dns-zone)",
    ),
    "domains": (
        "Attributes of allinkl_domains, the Terraform data source that lists the domains of an all-inkl.com account with path, PHP version, DKIM selector and TLS.",
        "[Subdomains, PHP and Let's Encrypt](/docs/subdomains)",
    ),
    "subdomains": (
        "Attributes of allinkl_subdomains, the Terraform data source that lists the subdomains of an all-inkl.com account with path, PHP version and TLS state.",
        "[Subdomains, PHP and Let's Encrypt](/docs/subdomains)",
    ),
    "mail_filters": (
        "Attributes of allinkl_mail_filters, the Terraform data source that lists the spam and content filters a mailbox at all-inkl.com can use.",
        "[Mailboxes and forwards](/docs/mail#filters)",
    ),
    "ftp_users": (
        "Attributes of allinkl_ftp_users, the Terraform data source that lists the FTP logins of an all-inkl.com account with directory and permissions.",
        "[Databases, FTP, cronjobs and dynamic DNS](/docs/databases-ftp-cronjobs)",
    ),
    "databases": (
        "Attributes of allinkl_databases, the Terraform data source that lists the MySQL databases of an all-inkl.com account with comment and allowed hosts.",
        "[Databases, FTP, cronjobs and dynamic DNS](/docs/databases-ftp-cronjobs)",
    ),
    "cronjobs": (
        "Attributes of allinkl_cronjobs, the Terraform data source that lists the cronjobs of an all-inkl.com account with URL, schedule and ID.",
        "[Databases, FTP, cronjobs and dynamic DNS](/docs/databases-ftp-cronjobs)",
    ),
    "ddns_users": (
        "Attributes of allinkl_ddns_users, the Terraform data source that lists the dynamic DNS logins of an all-inkl.com account with host and current address.",
        "[Databases, FTP, cronjobs and dynamic DNS](/docs/databases-ftp-cronjobs)",
    ),
}

CHARS = "At least 8 characters."
# Resource, argument: default and limits as the schema has them, and the sentence for a limit. A default becomes a
# sentence of its own, except where the description names it already.
ARGUMENTS = {
    "dns_record": {"name": ('""',), "aux": ("0", "Between(0, 65535)", "0 to 65535.")},
    "mail_account": {
        "password": (None, "LengthAtLeast(8)", CHARS),
        "password_wo": (None, "LengthAtLeast(8)", CHARS),
        "copy_addresses": (None, "SizeAtMost(10)", "At most 10 addresses."),
        "state": ('"active"',),
        "webmail_autologin": ("true",),
        "content_type": ('"text"',),
    },
    "mail_forward": {"targets": (None, "SizeBetween(1, 10)", "")},
    "subdomain": {"active": ("true",), "path": ('"/"',), "redirect_status": ("0",)},
    "domain_settings": {},
    "tls_certificate": {"active": ("true",), "force_https": ("false",), "hsts_max_age": ("-1", "AtLeast(-1)", "")},
    "ftp_user": {
        "password": (None, "LengthAtLeast(8)", CHARS),
        "password_wo": (None, "LengthAtLeast(8)", CHARS),
        "path": ('"/"',),
        **{argument: ("true",) for argument in ("read", "write", "list", "virus_scan")},
    },
    "database": {"password": (None, "LengthAtLeast(8)", CHARS), "password_wo": (None, "LengthAtLeast(8)", CHARS)},
    "cronjob": {
        **{argument: ('"*"',) for argument in ("minute", "hour", "day_of_month", "month", "day_of_week")},
        "protocol": ('"https"',),
        "mail_subject": ('"default"',),
        "active": ("true",),
    },
    "ddns_user": {
        "password": (None, "LengthAtLeast(8)", CHARS),
        "password_wo": (None, "LengthAtLeast(8)", CHARS),
        "dual_stack": ("false",),
    },
}


def fail(message: str) -> None:
    sys.exit(f"provider-reference.py: {message}")


def front(source: str, **fields: object) -> str:
    def value(v: object) -> str:
        return str(v) if isinstance(v, int) else '"' + str(v).replace('"', '\\"') + '"'

    if not 80 <= len(str(fields["description"])) <= 160:
        fail(f"the description for {source} has {len(str(fields['description']))} characters, not 80 to 160")
    return "\n".join(["---", MADE.format(source=source), *(f"{k}: {value(v)}" for k, v in fields.items()), "---", "", ""])


def schema(text: str) -> dict[str, list[str]]:
    """Every argument in a piece of Go source with the default and the limits that its schema gives it.

    Not among them, because the descriptions have them: lists of allowed values and patterns, and minimum lengths below 8.
    """
    found: dict[str, list[str]] = {}
    helpers: dict[str, list[str]] = {}  # field := func(desc string) schema.StringAttribute
    names: list[str] = []
    helper = ""
    for line in text.splitlines():
        if match := re.match(r"\s*(\w+) := func\(.*\) schema\.\w+Attribute \{", line):
            helper, names = match[1], []
            helpers[helper] = []
        elif match := re.match(r'\s*"(\w+)":\s*(\w+)\(', line):
            if match[2] in helpers:
                found.setdefault(match[1], []).extend(helpers[match[2]])
            continue
        elif match := re.match(r'\s*(?:attrs\[)?"(\w+)"(?:\] =|:)\s*schema\.\w+Attribute\{', line):
            helper, names = "", [match[1]]
            found.setdefault(match[1], [])
        elif match := re.match(r"\s*attrs := (\w+)Password\.attributes\(", line):
            name = "http_password" if match[1] == "cronjob" else "password"
            helper, names = "", [name, f"{name}_wo"]
            for n in names:
                found.setdefault(n, [])
        facts = re.findall(r"Default:\s*\w+default\.Static\w+\((.*?)\)", line)
        limits = re.findall(r"\b(?:Size|Length)?(?:AtLeast|AtMost|Between)\([^)]*\)", line)
        facts += [limit for limit in limits if not re.fullmatch(r"LengthAtLeast\([1-7]\)", limit)]
        if not facts:
            continue
        if helper:
            helpers[helper] += facts
        elif names:
            for n in names:
                found[n] += facts
        else:
            fail(f"internal/provider: no argument for {line.strip()}")
    return found


def check_arguments() -> None:
    """ARGUMENTS has what the schema has, no more and no less."""
    host = (SOURCE / "host.go").read_text().split("func hostTLSDataAttribute", 1)[0]
    for name, listed in ARGUMENTS.items():
        text = (SOURCE / f"{name}_resource.go").read_text()
        found = schema(host) if "hostSettingsAttributes()" in text else {}
        found.update(schema(text))
        real = {argument: sorted(facts) for argument, facts in found.items() if facts}
        here = {argument: sorted(f for f in entry[:2] if f is not None) for argument, entry in listed.items()}
        if real != here:
            changed = sorted(a for a in real.keys() | here.keys() if real.get(a) != here.get(a))
            fail(
                f"defaults and limits of allinkl_{name} in internal/provider/ and in ARGUMENTS of this script differ: "
                + "; ".join(f"{a}: {real.get(a, 'none')}, here {here.get(a, 'none')}" for a in changed)
            )
    if set(ARGUMENTS) != set(RESOURCES):
        fail("ARGUMENTS and RESOURCES list different resources")


def arguments(name: str, text: str) -> str:
    """The page of a resource with the defaults and limits of ARGUMENTS."""
    for argument, entry in ARGUMENTS[name].items():
        default, limit = entry[0], entry[2] if len(entry) > 2 else ""

        def add(match: re.Match[str]) -> str:
            line = match[0]
            if limit:
                line += f" {limit}"
            if default is not None and "default" not in line:
                line += " Default: the empty string." if default == '""' else f" Default: `{default.strip(chr(34))}`."
            return line

        # The first one: the arguments come before the read-only attributes and the nested schemas.
        text, count = re.subn(rf"^- `{argument}` \((?!.*Read-only).*$", add, text, count=1, flags=re.M)
        if not count:
            fail(f"docs/resources/{name}.md: no line for {argument}")
    return text


def body(name: str) -> str:
    """A page of docs/ without its front matter and h1, with the notes as the site writes them."""
    text = (DOCS / name).read_text().split("---\n", 2)[2]
    text = re.sub(r"^# .*\n+", "", text.lstrip(), count=1)
    text = text.replace("<!-- schema generated by tfplugindocs -->\n", "")
    kinds = {"->": "NOTE", "~>": "IMPORTANT", "!>": "WARNING"}

    def note(match: re.Match[str]) -> str:
        return "\n".join([f"> [!{kinds[match[1]]}]", *(f"> {line}" for line in match[2].splitlines())])

    # Only outside of code: a block of examples never starts a paragraph with one of these.
    text = re.sub(r"^(->|~>|!>) ((?:.+(?:\n|\Z))+)", lambda m: note(m) + "\n", text, flags=re.M)
    text = re.sub(r"^> \*\*NOTE\*\*: ", "> [!NOTE]\n> ", text, flags=re.M)
    # The anchors of nested schemas: the heading's own one serves, and no HTML is left in the Markdown of the page.
    anchors = {
        match[1]: "#" + re.sub(r"[^\w -]", "", match[2].lower()).strip().replace(" ", "-")
        for match in re.finditer(r'<a id="(nestedatt--[^"]+)"></a>\n### (.+)', text)
    }
    text = re.sub(r'<a id="nestedatt--[^"]+"></a>\n', "", text)
    text = re.sub(r"\(#(nestedatt--[\w-]+)\)", lambda m: f"({anchors[m[1]]})", text)
    text = text.replace("(see the changelog)", "(see [Upgrade to 1.0](/docs/upgrade-to-1-0#rewrite-the-filters))")
    return example_domains(text.strip()) + "\n"


def example_domains(text: str) -> str:
    """The site has one example domain, example.org, and example.net for somebody else's. docs/ has .com and .org."""
    if "example.net" in text:
        fail("docs/ uses example.net now: example_domains() would mix two domains")
    return re.sub(r"example[._](com|org)", lambda m: m[0][:-3] + {"com": "org", "org": "net"}[m[1]], text)


def lead(text: str) -> tuple[str, str]:
    """The first paragraph and the rest."""
    first, _, rest = text.partition("\n\n")
    return first, rest


def sentence(text: str) -> str:
    """The first sentence, for a table. A point inside all-inkl.com does not end one."""
    return re.split(r"(?<=\.)\s", text.replace("\n", " "), maxsplit=1)[0]


def import_id(name: str) -> str:
    script = SITE.parent / f"examples/resources/allinkl_{name}/import.sh"
    return example_domains(script.read_text().strip().splitlines()[-1].split()[-1])


PROVIDER_NOTES = """
## Two-factor authentication

A PIN serves one login, and `tofu apply` logs in twice: once for the plan and once for the changes. So a PIN in `otp`
suits a run of `tofu plan -out` or of `tofu apply` with a saved plan, and not a plain `tofu apply`. See
[two-factor authentication](/docs/credentials#two-factor-authentication).

## Endpoints

Two environment variables that have no argument send the provider to another API than the one of all-inkl.com. They are
there for tests against a simulated API:

| Variable | Replaces |
|---|---|
| `KAS_AUTH_ENDPOINT` | the address of the login |
| `KAS_API_ENDPOINT` | the address of all other calls |

> [!WARNING]
> The host in `KAS_AUTH_ENDPOINT` receives the login and the password or its digest. The one in `KAS_API_ENDPOINT`
> receives every password and private key that a resource sets. Do not set them in a shell or a CI job that works on a
> real account. The provider accepts `https` addresses, and `http` on the loopback interface only.

More about the login: [Credentials and state](/docs/credentials). Why calls wait:
[Flood protection](/docs/flood-protection).
"""


def render() -> dict[pathlib.Path, str]:
    check_arguments()
    out: dict[pathlib.Path, str] = {}
    out[PAGES / "provider-configuration.md"] = (
        front(
            "docs/index.md",
            title="Provider configuration",
            weight=90,
            description="Every argument of the allinkl provider block with its environment variable and default: login, password, auth_type, otp and session_lifetime.",
        )
        + body("index.md")
        + PROVIDER_NOTES
    )
    # The weights start far above those of the guides: llms.txt sorts all pages in one list.
    for folder, kind, entries, start in (("resources", "resource", RESOURCES, 1000), ("data-sources", "data source", DATA_SOURCES, 2000)):
        present = {p.stem for p in (DOCS / folder).glob("*.md")}
        if present != set(entries):
            fail(f"docs/{folder} and the list in this script differ: {', '.join(sorted(present ^ set(entries)))}")
        for weight, (name, (description, guide)) in enumerate(entries.items(), start=start):
            first, rest = lead(body(f"{folder}/{name}.md"))
            if kind == "resource":
                rest = arguments(name, rest)
            out[PAGES / folder / f"{name}.md"] = (
                front(f"docs/{folder}/{name}.md", title=f"allinkl_{name} {kind}", linkTitle=f"allinkl_{name}", weight=weight, description=description)
                + f"{first}\n\nGuide: {guide}.\n\n{rest}"
            )

    rows = [
        f"| [{{{{< name allinkl_{n} >}}}}](/docs/resources/{n}) | {sentence(lead(body(f'resources/{n}.md'))[0])} | `{import_id(n)}` |" for n in RESOURCES
    ]
    out[PAGES / "resources/_index.md"] = (
        front(
            "docs/resources and examples/",
            title="Resources and their import IDs",
            linkTitle="Resources",
            weight=100,
            description="The ten resources of the allinkl provider for Terraform and OpenTofu, what each one manages at all-inkl.com, and the ID that terraform import takes.",
        )
        + "The allinkl provider has ten resources for what an account at all-inkl.com holds. Each page lists every argument\n"
        "and attribute, generated from the schema of the provider. How to bring in what exists already is described in\n"
        "[Import existing objects](/docs/import).\n\n"
        "| Resource | What it does | Import ID, for example |\n|---|---|---|\n" + "\n".join(rows) + "\n"
    )
    rows = [f"| [{{{{< name allinkl_{n} >}}}}](/docs/data-sources/{n}) | {sentence(lead(body(f'data-sources/{n}.md'))[0])} |" for n in DATA_SOURCES]
    out[PAGES / "data-sources/_index.md"] = (
        front(
            "docs/data-sources",
            title="Data sources",
            weight=110,
            description="The eight data sources of the allinkl provider for Terraform and OpenTofu. Each one lists all objects of one kind in an all-inkl.com account.",
        )
        + "The allinkl provider has eight data sources. Each one reads a whole list with a single call to the KAS API: all\n"
        "records of a zone, all domains, all databases. None of them returns a password.\n\n"
        "| Data source | What it reads |\n|---|---|\n" + "\n".join(rows) + "\n"
    )
    return out


def main() -> None:
    parser = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    mode = parser.add_mutually_exclusive_group(required=True)
    mode.add_argument("--write", action="store_true")
    mode.add_argument("--check", action="store_true")
    write = parser.parse_args().write

    pages = render()
    stale = {p for folder in ("resources", "data-sources") for p in (PAGES / folder).glob("*.md")} - set(pages)
    differs = bool(stale)
    for page in sorted(stale):
        print(f"{page.relative_to(SITE)}: no such page in docs/")
        if write:
            page.unlink()
    for page, new in pages.items():
        old = page.read_text() if page.exists() else ""
        if old == new:
            continue
        differs = True
        if write:
            page.parent.mkdir(parents=True, exist_ok=True)
            page.write_text(new)
        else:
            name = str(page.relative_to(SITE))
            sys.stdout.writelines(difflib.unified_diff(old.splitlines(True), new.splitlines(True), name, "docs/"))
    if differs and not write:
        sys.exit("The reference does not match docs/. Run site/provider-reference.py --write.")


main()
