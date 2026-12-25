#!/usr/bin/env python3
"""Checks docs/openapi.yaml against the code. Run it from the repository root.

It fails when:
  * the file is not a valid OpenAPI document;
  * a route in internal/routes/routes.go is not documented, or the file documents a route that does not exist;
  * the success status of an operation differs from the one its handler returns;
  * a handler can return an error status (400, 404, 409, ...) that the operation does not document,
    or the operation documents an error status its handler never returns.

401, 403, 429 and 500 may be documented without a matching handler branch: they come from middleware.

Requires: pip install pyyaml openapi-spec-validator
"""
import glob
import re
import sys

import yaml
from openapi_spec_validator import validate

SPEC = "docs/openapi.yaml"
ROUTES = "internal/routes/routes.go"
HANDLERS = "internal/handler/*_handler.go"

# Served outside /api/v1 by main.go, so they are not in routes.go.
ROOT_PATHS = {"/livez", "/readyz", "/metrics"}
# Status codes that may come from middleware instead of the handler.
MIDDLEWARE_CODES = {401, 403, 429, 500}

NAME2CODE = {
    "OK": 200, "Created": 201, "BadRequest": 400, "Unauthorized": 401, "Forbidden": 403,
    "NotFound": 404, "Conflict": 409, "TooManyRequests": 429, "InternalServerError": 500,
    "ServiceUnavailable": 503,
}


def handler_codes():
    """Maps (HandlerStruct, method) to the HTTP status codes that method can return."""
    codes = {}
    for path in glob.glob(HANDLERS):
        parts = re.split(r"\nfunc \(h \*(\w+)\) (\w+)\(c fiber\.Ctx\) error \{", open(path).read())
        for i in range(1, len(parts), 3):
            body = parts[i + 2].split("\nfunc ")[0]
            found = {NAME2CODE[n] for n in re.findall(r"fiber\.Status(\w+)", body) if n in NAME2CODE}
            codes[(parts[i], parts[i + 1])] = found
    return codes


def routes():
    """Yields (http method, openapi path, handler struct, handler method) for every route."""
    src = open(ROUTES).read()
    groups = dict(re.findall(r'\t(\w+) := api\.Group\("([^"]*)"', src))
    for line in src.splitlines():
        m = re.match(r'\t(\w+)\.(Get|Post|Put|Delete)\("([^"]*)",.*?(\w+Handler)\.(\w+)\)\s*$', line)
        if not m:
            continue
        group, method, path, handler_var, handler_method = m.groups()
        prefix = groups.get(group, "")
        full = prefix if path == "/" else prefix + path
        full = re.sub(r":(\w+)", r"{\1}", full)
        yield method.lower(), full, handler_var[0].upper() + handler_var[1:], handler_method


def main():
    problems = []

    spec = yaml.safe_load(open(SPEC))
    try:
        validate(spec)
    except Exception as exc:  # the validator raises several exception types
        # The message can contain the whole document, so only keep the start of it.
        message = str(exc).splitlines()[0] if str(exc) else type(exc).__name__
        if len(message) > 300:
            message = message[:300] + " ..."
        print(f"{SPEC} is not a valid OpenAPI document: {message}")
        return 1

    code_by_handler = handler_codes()
    found_routes = list(routes())
    if not found_routes:
        print(f"No routes could be read from {ROUTES}; the parser in this script needs an update.")
        return 1

    seen = set()
    for method, path, handler, fn in found_routes:
        seen.add((method, path))
        operation = spec["paths"].get(path, {}).get(method)
        label = f"{method.upper()} {path}"
        if operation is None:
            problems.append(f"{label}: exists in {ROUTES} but is not documented")
            continue

        from_handler = code_by_handler.get((handler, fn))
        if from_handler is None:
            problems.append(f"{label}: handler {handler}.{fn} was not found")
            continue

        documented = {int(code) for code in operation["responses"]}

        handler_success = {c for c in from_handler if c < 300}
        documented_success = {c for c in documented if c < 300}
        if handler_success != documented_success:
            problems.append(f"{label}: handler answers {sorted(handler_success)} but the spec documents {sorted(documented_success)}")

        missing = (from_handler - {200, 201}) - documented
        if missing:
            problems.append(f"{label}: handler can answer {sorted(missing)} which the spec does not document")

        phantom = {c for c in documented if c >= 400} - from_handler - MIDDLEWARE_CODES
        if phantom:
            problems.append(f"{label}: the spec documents {sorted(phantom)} which the handler never returns")

    for path, operations in spec["paths"].items():
        if path in ROOT_PATHS:
            continue
        for method in operations:
            if (method, path) not in seen:
                problems.append(f"{method.upper()} {path}: documented but there is no such route in {ROUTES}")

    for path in ROOT_PATHS:
        if path not in spec["paths"]:
            problems.append(f"GET {path}: served by main.go but not documented")

    if problems:
        print(f"{SPEC} does not match the code:")
        for problem in problems:
            print(f"  - {problem}")
        return 1

    print(f"{SPEC} is valid and matches {len(found_routes)} routes.")
    return 0


if __name__ == "__main__":
    sys.exit(main())
