"""Extract the native Content Type validation element type from terraform providers schema -json."""
import json
import sys


def attribute_type(attribute):
    if "type" in attribute:
        return attribute["type"]
    nested = attribute["nested_type"]
    obj = ["object", {key: attribute_type(child) for key, child in nested["attributes"].items()}]
    mode = nested["nesting_mode"]
    return obj if mode == "single" else [mode, obj]


schema = json.load(sys.stdin)["provider_schemas"]["registry.terraform.io/cysp/contentful"]
fields = schema["resource_schemas"]["contentful_content_type"]["block"]["attributes"]["fields"]
field = fields["nested_type"]["attributes"]
item = field["items"]["nested_type"]["attributes"]
validations = attribute_type(field["validations"])
if validations != attribute_type(item["validations"]):
    sys.exit("field and item validation types differ")
if validations[0] != "list" or validations[1][0] != "object":
    sys.exit("expected the native list of validation objects")
print(json.dumps(validations[1], indent=2, sort_keys=True))
