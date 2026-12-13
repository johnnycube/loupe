#!/usr/bin/env python3
"""Names from the source of the gallery-dl version the Dockerfile pins.

The check of configs from the web (gdlconfig.go) needs two things from gallery-dl:
the names of its sites, the only names that may hold an object, and the names of
all its options, which the tests use to try every option that is not allowed.

    scripts/gallery-dl-names.py           write gdlsites.go and testdata/gallery-dl-options.json
    scripts/gallery-dl-names.py --check   fail if the pinned version needs a person to look

The check fails when an option from docs/web-configs.md is read in a part of
gallery-dl that did not read it before and is no site module, or when a site has the
name of an option. Both can give an accepted config a new meaning. It only lists
site modules that read an allowed option for the first time, which most releases
have: the kinds of value the check accepts leave little room there. New sites and
new options are refused until somebody adds them.

It also fails on a new host pattern that fits more names than its site has, such as
"site\\d?\\.com". If the module takes the host from the address, anybody can register
such a name and get the logins for the site, so siteHosts in gdlconfig.go has to
know the real ones. Other changes to patterns with several names are listed.

If the names were written for the pinned version, the check has nothing to do and
needs no network.

Nothing from gallery-dl is run, its source is only parsed.
"""

import ast
import hashlib
import io
import json
import pathlib
import re
import sys
import tarfile
import urllib.request

ROOT = pathlib.Path(__file__).resolve().parent.parent
SITES = ROOT / "gdlsites.go"
OPTIONS = ROOT / "testdata" / "gallery-dl-options.json"

# The functions gallery-dl reads its configuration with.
READERS = {
    "config", "config2", "config_accumulate", "config_instance", "cfg", "oauth_config",
    "_config_shared", "_config_shared_accumulate", "getg", "interpolate", "accumulate",
}
# Built from two parts in job.py: "<target>-<kind>".
TARGETS = ("file", "image", "post", "child", "chapter")
KINDS = ("filter", "range", "unique")
# Read through a variable, so the parser below cannot see them.
MORE = {
    "config-map": "config", "date-min": "extractor/common", "date-max": "extractor/common",
    "id-min": "extractor/reddit", "id-max": "extractor/reddit", "styles": "extractor/steamgriddb",
    "dimensions": "extractor/steamgriddb", "file-types": "extractor/steamgriddb", "languages": "extractor/steamgriddb",
}
# Categories that are no sites.
NO_SITES = {"", "noop", "oauth", "test"}


def pinned():
    text = (ROOT / "Dockerfile").read_text()
    return re.search(r"^ARG GALLERY_DL_VERSION=(\S+)$", text, re.M)[1]


def source(version):
    """Return {path inside the package: text} of the release on PyPI."""
    with urllib.request.urlopen(f"https://pypi.org/pypi/gallery-dl/{version}/json", timeout=60) as r:
        files = json.load(r)["urls"]
    sdist = next(f for f in files if f["packagetype"] == "sdist")
    with urllib.request.urlopen(sdist["url"], timeout=120) as r:
        data = r.read()
    if hashlib.sha256(data).hexdigest() != sdist["digests"]["sha256"]:
        sys.exit("gallery-dl: checksum of the download does not match")
    out = {}
    with tarfile.open(fileobj=io.BytesIO(data)) as tar:
        for m in tar:
            path = m.name.partition("/")[2]
            if m.isfile() and (path.startswith("gallery_dl/") and path.endswith(".py") or path == "docs/configuration.rst"):
                out[path] = tar.extractfile(m).read().decode()
    return out


def strings(node):
    return [n.value for n in ast.walk(node) if isinstance(n, ast.Constant) and isinstance(n.value, str)]


def read_options(tree):
    """Yield the option names a module reads."""
    for call in ast.walk(tree):
        if not isinstance(call, ast.Call):
            continue
        func = call.func
        name = getattr(func, "attr", getattr(func, "id", ""))
        args = call.args
        if name == "get" and getattr(getattr(func, "value", None), "id", "") == "config":
            args = args[1:]  # config.get(path, option)
        elif name not in READERS:
            continue
        elif name in ("interpolate", "accumulate"):
            args = args[1:]
        for arg in args[:2 if name == "config2" else 1]:
            if isinstance(arg, ast.Constant) and isinstance(arg.value, str):
                yield arg.value


def read_sites(tree):
    """Yield the site names a module defines: categories and their instances."""
    for node in ast.walk(tree):
        if isinstance(node, ast.Assign) and isinstance(node.value, ast.Constant):
            if getattr(node.targets[0], "id", "") in ("category", "basecategory"):
                yield node.value.value
        elif isinstance(node, ast.Call) and getattr(node.func, "attr", "") == "update" and node.args:
            # BASE_PATTERN = SomeExtractor.update({"name": {"root": ...}})
            arg = node.args[0]
            if isinstance(arg, ast.Dict) and arg.values and all(isinstance(v, ast.Dict) for v in arg.values):
                yield from (k.value for k in arg.keys)


def old_names(tree):
    """Yield the former site names config.remap_categories() still accepts."""
    for node in ast.walk(tree):
        if isinstance(node, ast.FunctionDef) and node.name == "remap_categories":
            for t in ast.walk(node):
                if isinstance(t, ast.Tuple) and len(t.elts) == 2 and len(strings(t)) == 2:
                    yield from strings(t)


def fold(node, names):
    """Put a pattern together from its parts. What is not known becomes a space."""
    if isinstance(node, ast.Constant):
        return str(node.value)
    if isinstance(node, ast.Name):
        return names.get(node.id, " ")
    if isinstance(node, ast.BinOp):
        return fold(node.left, names) + fold(node.right, names)
    if isinstance(node, ast.JoinedStr):
        return "".join(fold(v, names) for v in node.values)
    if isinstance(node, ast.FormattedValue):
        return fold(node.value, names)
    return " "


def read_patterns(tree):
    """Yield the address patterns of a module, and its lists of host names."""
    names = {}
    for node in ast.walk(tree):  # the module's own level comes first
        if isinstance(node, ast.Assign) and isinstance(node.targets[0], ast.Name):
            name = node.targets[0].id
            if name == "pattern" or name.endswith("PATTERN"):
                names[name] = fold(node.value, names)
                yield names[name]
            elif name.endswith("DOMAINS"):
                yield "|".join(re.escape(h) for h in strings(node.value))
        elif isinstance(node, ast.Dict):
            for k, v in zip(node.keys, node.values):
                if isinstance(k, ast.Constant) and k.value == "pattern":
                    yield fold(v, names)


def host(pattern):
    """Cut the part for the host out of a pattern."""
    pattern = re.sub(r"\(\?:https\??://\)\??|https\??://", "", pattern)
    i, in_class = 0, False
    while i < len(pattern):
        c = pattern[i]
        if c == "\\":
            i += 1
        elif c in "[]":
            in_class = c == "["
        elif c == "/" and not in_class:
            break
        i += 1
    return pattern[:i].rstrip("(")


# One character out of many, and a subdomain made of such characters.
FREE = r"(?:\[(?:\^|[^]]*(?:\\[wd]|\w-\w))[^]]*\]|\\[wd])"
SUBDOMAIN = rf"(?:{FREE}(?:[+*?]|\{{[\d,]+\}})?)+\)?\\\.\)?\??(?=(?:\(\?:|\()*[\w-]+\\?\.)"


def is_open(pattern):
    """Tell whether a host pattern fits names nobody wrote down, subdomains aside."""
    pattern = re.sub(SUBDOMAIN, "", pattern)
    dots = re.search(r"(?<!\\)\.", pattern)
    if r"\." not in pattern:
        return bool(re.search(FREE, pattern))  # the whole host is free
    return bool(dots or re.search(rf"{FREE}|[a-z][+*]", pattern))


def collect(version):
    files = source(version)
    options = {f"{t}-{k}": {"job"} for t in TARGETS for k in KINDS} | {k: {m} for k, m in MORE.items()}
    sites, hosts = set(), {}
    for path, text in files.items():
        if path.endswith(".rst"):
            for name in re.findall(r"^(?:extractor|downloader|output|postprocessor|cache)\.(?:\S+\.)?([a-z0-9-]+)$", text, re.M):
                options.setdefault(name, set())
            continue
        module = path.removeprefix("gallery_dl/").removesuffix(".py")
        tree = ast.parse(text)
        for name in read_options(tree):
            options.setdefault(name, set()).add(module)
        if module.startswith("extractor/"):
            sites |= {s for s in read_sites(tree) if isinstance(s, str)}
            if found := {h for p in read_patterns(tree) if re.search(r"[\[(+*|? ]|\\[wd]|(?<!\\)\.", h := host(p))}:
                hosts[module.removeprefix("extractor/")] = sorted(found)
        elif module == "config":
            sites |= set(old_names(tree))
    sites -= NO_SITES
    return {
        "version": version,
        "options": {k: sorted(v) for k, v in sorted(options.items())},
        # A site with the name of an option cannot be told from it.
        "ambiguous": sorted(sites & set(options)),
        "sites": sorted(sites - set(options)),
        "hosts": dict(sorted(hosts.items())),
    }


def write(new):
    words, line, lines = new["sites"], "\t", []
    for w in words:
        if len(line) + len(w) > 92:
            lines.append(line.rstrip())
            line = "\t"
        line += w + " "
    lines.append(line.rstrip())
    SITES.write_text(
        "// Code generated by scripts/gallery-dl-names.py; DO NOT EDIT.\n\npackage main\n\nimport \"strings\"\n\n"
        f"// siteNames are the sites of gallery-dl {new['version']}, with the former names it still\n"
        "// accepts and without the names that are options as well.\n"
        "var siteNames = strings.Fields(`\n" + "\n".join(lines) + "`)\n"
    )
    OPTIONS.parent.mkdir(exist_ok=True)
    OPTIONS.write_text(json.dumps(new, indent=1) + "\n")


def allowed():
    text = (ROOT / "docs" / "web-configs.md").read_text()
    section = text.partition("\n## Options\n")[2].partition("\n## ")[0]
    return set(re.findall(r"`([a-z0-9-]+)`", section))


def check(old, new):
    """Return what needs a look before the version can be used, and what is worth one."""
    problems, notes = [], []
    for name in sorted(allowed() & set(old["options"])):
        for module in sorted(set(new["options"].get(name, [])) - set(old["options"][name])):
            text = f"the allowed option {name} is now read in {module}"
            site = module.startswith("extractor/") and module != "extractor/common"
            (notes if site else problems).append(text)
    for name in sorted(set(old["sites"]) & set(new["options"])):
        problems.append(f"the site {name} has the name of an option now")
    for module, patterns in new["hosts"].items():
        for p in sorted(set(patterns) - set(old["hosts"].get(module, []))):
            (problems if is_open(p) else notes).append(f"{module} has a new pattern for hosts: {p}")
    return problems, notes


def main():
    version, old = pinned(), json.loads(OPTIONS.read_text()) if OPTIONS.exists() else {}
    checking = sys.argv[1:] == ["--check"]
    if checking and old.get("version") == version:
        print(f"gallery-dl {version}: names are up to date")
        return
    new = collect(version)
    if not checking:
        write(new)
        print(f"gallery-dl {new['version']}: {len(new['sites'])} sites, {len(new['options'])} options")
        return
    problems, notes = check(old, new)
    print(f"gallery-dl {new['version']}, names written for {old['version']}:", *(notes or ["nothing new"]), sep="\n  ")
    if problems:
        print("\nThis can give a config or an address from the web a new meaning:", *problems, sep="\n  ")
        sys.exit("Look at each place (docs/web-configs.md says what for), then run: make gallery-dl-names")


if __name__ == "__main__":
    main()
