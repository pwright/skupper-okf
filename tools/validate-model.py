#!/usr/bin/env python3
"""Structural validation for generated/skupper/model.json.

Checks that the file parses as JSON, has all required top-level keys,
and that every entity has the required fields (id, name).
Exits non-zero on failure.
"""

import json
import sys
from pathlib import Path

REQUIRED_KEYS = [
    "schema_version",
    "intents",
    "capabilities",
    "resources",
    "implementation_mechanisms",
    "functions",
    "configuration_entities",
]

ENTITY_KEYS = {
    "intents": ["id", "name"],
    "capabilities": ["id", "name"],
    "resources": ["id", "name", "provenance"],
    "implementation_mechanisms": ["id", "name", "provenance"],
    "functions": ["id", "name", "provenance"],
    "configuration_entities": ["id", "name", "provenance"],
}

PROVENANCE_REQUIRED = ["repository", "file_path", "extraction_method"]
VALID_EXTRACTION_METHODS = {"extracted", "inferred", "curated"}


def validate(path: Path) -> list[str]:
    errors = []

    try:
        model = json.loads(path.read_text())
    except json.JSONDecodeError as e:
        return [f"JSON parse error: {e}"]
    except FileNotFoundError:
        return [f"File not found: {path}"]

    for key in REQUIRED_KEYS:
        if key not in model:
            errors.append(f"Missing top-level key: {key!r}")

    for section, required_fields in ENTITY_KEYS.items():
        entities = model.get(section, [])
        if not isinstance(entities, list):
            errors.append(f"{section!r} must be a list")
            continue
        for i, entity in enumerate(entities):
            loc = f"{section}[{i}]"
            for field in required_fields:
                if field not in entity:
                    errors.append(f"{loc}: missing required field {field!r}")
            if "provenance" in required_fields and "provenance" in entity:
                prov = entity["provenance"]
                for pf in PROVENANCE_REQUIRED:
                    if pf not in prov:
                        errors.append(f"{loc}.provenance: missing {pf!r}")
                method = prov.get("extraction_method", "")
                if method not in VALID_EXTRACTION_METHODS:
                    errors.append(
                        f"{loc}.provenance.extraction_method: {method!r} not in {VALID_EXTRACTION_METHODS}"
                    )

    return errors


def main() -> None:
    path = Path(sys.argv[1]) if len(sys.argv) > 1 else Path("generated/skupper/model.json")
    errors = validate(path)
    if errors:
        print(f"model.json validation FAILED ({len(errors)} error(s)):")
        for e in errors:
            print(f"  {e}")
        sys.exit(1)
    else:
        print(f"model.json OK — {path}")


if __name__ == "__main__":
    main()
