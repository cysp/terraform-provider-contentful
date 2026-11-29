"""Run with python3 tflint/test_cli.py and TFLint on PATH."""
import json
import os
from pathlib import Path
import subprocess
import tempfile
import unittest


MODULE = Path(__file__).resolve().parent
ERROR = "contentful_field_validation"
WARNING = "contentful_field_validation_advisory"
UNKNOWN = "contentful_field_validation_unknown"
ENTRY = {"type": "Contentful:Entry", "source": "crn:contentful:::content:spaces/other",
         "contentTypes": ["post"]}
EXTERNAL = {"type": "Shopify:Product"}


def resource_node(sources, name="resource-hyperlink"):
    return {"nodes": {name: {"validations": [{"size": {"min": 0}}],
                             "allowedResources": sources}}}


# Each row supplies a field, its validation JSON and the expected diagnostic
# suffixes. Locations and TFLint's rule identity/severity are checked below.
CASES = [
    ("Integer", {"in": [1, -2, 3.0]}, []),
    ("Integer", {"in": [0.5]}, [(ERROR, ".in[0] must be an integer")]),
    ("Symbol", {"in": ["", "news", "news"]}, []),
    ("Text", {"in": [2]}, [(ERROR, ".in[0] must be a string for Text")]),
    ("Number", {"in": [2.3]}, []),
    ("Symbol", {"in": ["v"] * 51}, [(WARNING, ".in exceeds the documented limit of 50 predefined values")]),
    ("Object", {"size": {"min": 0}}, []),
    ("RichText", {"size": {"max": 7}}, []),
    ("Array", {"size": {"min": "2"}}, [(WARNING, ".size.min is quoted. The CMA field table specifies a number")]),
    ("Text", {"size": {"min": "banana", "futureOption": True}}, [(ERROR, ".size.min must be a number or null")]),
    ("Integer", {"range": {"min": -2.5, "max": None}}, []),
    ("Number", {"range": {"min": 4, "max": 3}}, [(ERROR, ".range has min greater than max")]),
    ("Date", {"dateRange": {"min": None, "max": None, "before": None, "after": "2015-11-06T09:45"}}, []),
    ("Date", {"dateRange": {"min": "2015-11-06", "max": "2015-11-06T12:45:30.002+10:00"}}, []),
    ("Date", {"dateRange": {"min": "2020-02-30"}}, [(WARNING, ".dateRange.min is outside the documented ISO 8601 date and time formats")]),
    ("Date", {"dateRange": {"min": "2020-02-02", "max": "2020-02-01"}}, [(ERROR, ".dateRange has min later than max")]),
    ("Text", {"regexp": {"pattern": "^[a-z]+$", "flags": None}, "message": None}, []),
    ("Symbol", {"prohibitRegexp": {"pattern": "admin", "flags": "gimsu"}}, []),
    ("Symbol", {"regexp": {"pattern": 1}}, [(ERROR, ".regexp.pattern must be a string")]),
    ("Symbol", {"prohibitRegexp": {"flags": "i"}}, [(ERROR, ".prohibitRegexp requires pattern")]),
    ("Text", {"regexp": {"pattern": "a(?=b)"}}, [(WARNING, ".regexp.pattern uses lookaround, which Contentful's RE2JS engine does not support")]),
    ("Text", {"regexp": {"pattern": r"(a)\1"}}, [(WARNING, ".regexp.pattern uses a backreference, which Contentful's RE2JS engine does not support")]),
    ("Text", {"regexp": {"pattern": "(a+)+"}}, [(WARNING, ".regexp.pattern contains a nested quantifier restricted by Contentful's RE2JS guidance")]),
    ("Text", {"regexp": {"pattern": r"\(\?=literal", "flags": "u"}}, []),
    ("Integer", {"unique": False, "message": ""}, []),
    ("Text", {"unique": True}, [(WARNING, ".unique is documented for Symbol, Integer, Number fields (this field is Text)")]),
    ("Symbol", {"unique": "nope"}, [(ERROR, ".unique must be a boolean")]),
    ("Entry", {"linkContentType": ["my_doc", "ID.2-3"]}, []),
    ("Entry", {"linkContentType": ["space/id"]}, [(ERROR, ".linkContentType[0] must contain a Contentful resource ID (1–64 letters, digits, dots, underscores or hyphens)")]),
    ("Asset", {"linkContentType": ["post"]}, [(ERROR, ".linkContentType requires a Link to Entry (link_type is Asset)")]),
    ("Asset", {"linkMimetypeGroup": ["pdfdocument", "archive", "future-media"]}, []),
    ("Entry", {"linkMimetypeGroup": ["image"]}, [(ERROR, ".linkMimetypeGroup requires a Link to Asset (link_type is Entry)")]),
    ("Asset", {"assetFileSize": {"min": 0, "max": 1048576}}, []),
    ("Asset", {"assetFileSize": {"min": False}}, [(ERROR, ".assetFileSize.min must be a number or null")]),
    ("Asset", {"assetImageDimensions": {"width": {"min": None, "max": 400}}}, []),
    ("Asset", {"assetImageDimensions": {"height": []}}, [(ERROR, ".assetImageDimensions.height must be an object")]),
    ("RichText", {"enabledMarks": ["bold", "strikethrough", "subscript", "futureMark"]}, []),
    ("RichText", {"enabledMarks": ["itlaic"]}, [(WARNING, '.enabledMarks[0] is unrecognized. Did you mean "italic"?')]),
    ("RichText", {"enabledNodeTypes": ["text", "table", "paragraph", "blockquote", "quote", "table-row"]}, []),
    ("RichText", {"enabledNodeTypes": [None]}, [(ERROR, ".enabledNodeTypes[0] must be a string")]),
    ("RichText", {"nodes": {"entry-hyperlink": [{"linkContentType": ["doc"]}, {"size": {"min": None}, "message": None}],
                            "hyperlink": [{"size": {"min": 1}}]}}, []),
    ("RichText", {"nodes": {"embedded-asset-block": [{"linkContentType": []}]}},
     [(ERROR, ".nodes.embedded-asset-block[0].linkContentType does not apply to the Rich Text node embedded-asset-block")]),
    ("RichText", resource_node([ENTRY, EXTERNAL]), []),
    ("RichText", resource_node([EXTERNAL], "embedded-resource-inline"), []),
    ("RichText", resource_node([ENTRY], "embedded-resource-block"), []),
    ("RichText", resource_node([dict(ENTRY, source="bad")]),
     [(ERROR, ".nodes.resource-hyperlink.allowedResources[0].source must be a Contentful space or environment CRN")]),
    ("RichText", resource_node([dict(ENTRY, source="crn:contentful:::content:spaces/origin")]),
     [(ERROR, ".nodes.resource-hyperlink.allowedResources[0].source must identify a different space from space_id")]),
    ("RichText", resource_node([{"type": "Contentful:Entry", "source": ENTRY["source"]}]),
     [(ERROR, ".nodes.resource-hyperlink.allowedResources[0] requires contentTypes")]),
    ("RichText", resource_node([dict(ENTRY, contentTypes=[])]),
     [(ERROR, ".nodes.resource-hyperlink.allowedResources[0].contentTypes must contain at least one content type ID")]),
    ("RichText", resource_node([ENTRY, dict(ENTRY, source=ENTRY["source"] + "/environments/master")]),
     [(ERROR, ".nodes.resource-hyperlink.allowedResources[1] duplicates the source or external type at index 0")]),
    ("RichText", resource_node([EXTERNAL, EXTERNAL]),
     [(WARNING, ".nodes.resource-hyperlink.allowedResources[1] duplicates the source or external type at index 0")]),
    ("RichText", resource_node([]), [(WARNING, ".nodes.resource-hyperlink.allowedResources is outside the documented range of 1 to 20 allowed resources")]),
    ("RichText", {"enabledNodeTypes": ["embedded-resource-block"]},
     [(WARNING, ".enabledNodeTypes[0] enables embedded-resource-block. Contentful migration requires nodes.embedded-resource-block.allowedResources")]),
    ("Symbol", {"message": 9, "futureConstraint": True}, [(ERROR, ".message must be a string")]),
    ("Symbol", {"size": {"max": 2}, "unique": True}, [(WARNING, " combines validation rules. Contentful migration expects separate objects")]),
    ("RichText", {"nodes": {"resource-hyperlink": {"validations": []}}},
     [(WARNING, ".nodes.resource-hyperlink has no allowedResources. The Management SDK specifies it for resource nodes")]),
    ("RichText", {"nodes": {"resource-hyperlink": {"newResources": []}}}, []),
    ("RichText", {"nodes": {"resource-hyperlink": {"allowedResources": [EXTERNAL],
                 "validations": [{"allowedResources": [EXTERNAL]}]}}},
     [(WARNING, ".nodes.resource-hyperlink.validations[0].allowedResources belongs on a Rich Text resource node beside validations. ResourceLink fields use the Terraform allowed_resources attribute")]),
    ("Date", {"dateRange": {"after": "2022-01-01", "before": "2021-12-31"}},
     [(WARNING, ".dateRange has after later than before in migration dateRange bounds")]),
    ("Array", {"linkContentType": ["article"]},
     [(ERROR, ".linkContentType is documented for Link fields (this field is Array)")]),
    ("Symbol", {"futureConstraint": {"min": "not a Contentful range"}}, []),
]


class FieldValidationCLI(unittest.TestCase):
    @classmethod
    def setUpClass(cls):
        cls.install = tempfile.TemporaryDirectory()
        cls.addClassCleanup(cls.install.cleanup)
        cls.plugins = Path(cls.install.name) / "plugins"
        subprocess.run(["go", "install", "./cmd/tflint-ruleset-contentful"], cwd=MODULE,
                       env={**os.environ, "GOBIN": str(cls.plugins)}, check=True)

    def lint(self, source, *args, variables=None, filename="main.tf"):
        with tempfile.TemporaryDirectory() as directory:
            root = Path(directory)
            (root / ".tflint.hcl").write_text(
                'plugin "contentful" { enabled = true }\nplugin "terraform" { enabled = false }\n')
            (root / filename).write_text(source)
            if variables is not None:
                (root / "test.tfvars.json").write_text(json.dumps(variables))
                args = (*args, "--var-file=test.tfvars.json")
            run = subprocess.run(["tflint", "--format=json", *args], cwd=root,
                                 env={**os.environ, "TFLINT_PLUGIN_DIR": str(self.plugins)},
                                 capture_output=True, text=True)
        self.assertIn(run.returncode, (0, 2), run.stderr + run.stdout)
        result = json.loads(run.stdout)
        self.assertEqual(result["errors"], [])
        self.assertEqual(run.returncode, 2 if result["issues"] else 0)
        return result["issues"]

    def assertIssues(self, issues, expected, resource="example", filename="main.tf"):
        actual = [(i["range"]["filename"], i["range"]["start"]["line"], i["rule"]["name"],
                   i["rule"]["severity"], i["message"]) for i in issues]
        self.assertCountEqual(actual, [(filename, line, rule, "error" if rule == ERROR else "warning", f"contentful_content_type.{resource}.{msg}")
                                       for line, rule, msg in expected])

    def test_wire_contract(self):
        lines = ['resource "contentful_content_type" "example" {', '  space_id = "origin"', '  fields = [']
        expected = []
        for index, (kind, validation, findings) in enumerate(CASES):
            field = {"type": kind, "validations": [json.dumps(validation)]}
            if kind in ("Entry", "Asset"):
                field.update(type="Link", link_type=kind)
            lines.append(json.dumps(field) + ",")
            expected.extend((len(lines), rule, f"fields[{index}].validations[0]{suffix}")
                            for rule, suffix in findings)
        self.assertIssues(self.lint("\n".join(lines + ["  ]", "}"])), expected)

    def test_expressions_and_suppression(self):
        source = (MODULE / "testdata" / "expressions.tf").read_text()
        variable = '--var=threshold="banana"'
        expected = [
            (14, WARNING, 'fields[0].items.validations[1].link_content_type is unrecognized. Did you mean "linkContentType"?'),
            (5, ERROR, "fields[1].validations[0].size.min must be a number or null"),
            (23, ERROR, "fields[1].validations[2].size.min must be a number or null"),
        ]
        self.assertIssues(self.lint(source, variable), expected, "article")
        self.assertIssues(self.lint(source, variable, "--enable-rule=" + UNKNOWN), expected + [
            (24, UNKNOWN, "fields[1].validations[3].newConstraint is an unrecognized validation name")], "article")
        corrected = source.replace("link_content_type", "linkContentType").replace('"banana"', '3')
        self.assertIssues(self.lint(corrected, variables={"threshold": 3}), [])

    def test_unknown_inside_local_jsonencode(self):
        source = """variable "ids" { type = list(string) }
locals {
  encoded = jsonencode({ link_content_type = var.ids })
  fields  = [{ type = "Link", link_type = "Entry", validations = [local.encoded] }]
}
resource "contentful_content_type" "example" { fields = local.fields }
"""
        self.assertIssues(self.lint(source), [
            (3, WARNING, 'fields[0].validations[0].link_content_type is unrecognized. Did you mean "linkContentType"?')])

    def test_json_validation_strings(self):
        source = {"variable": {"limit": {"type": "number"}},
                  "resource": {"contentful_content_type": {"example": {
                      "fields": [{"type": "Symbol", "validations": [
                          "${jsonencode({size={min=var.limit}})}",
                          "${jsonencode({unique=var.limit})}"]}]}}}}
        self.assertIssues(self.lint(json.dumps(source), variables={"limit": 2}, filename="main.tf.json"),
                          [(1, ERROR, "fields[0].validations[1].unique must be a boolean")],
                          filename="main.tf.json")

    def test_unknown_inside_rich_text(self):
        source = """variable "unresolved" {}
resource "contentful_content_type" "example" {
  fields = [{ type="RichText", validations=[jsonencode({
    nodes = { "entry-hyperlink" = [{ size = { min = "x", max = var.unresolved } }] }
  })] }]
}"""
        self.assertIssues(self.lint(source), [
            (4, ERROR, "fields[0].validations[0].nodes.entry-hyperlink[0].size.min must be a number or null")])

    def test_reference_field_limit_and_item_target(self):
        items = [{"type": "ResourceLink"}, {"type": "Link"}, {"type": "Array", "items": {"type": "ResourceLink"}},
                 {"type": "RichText", "validations": [json.dumps({"enabledNodeTypes": ["embedded-resource-block"]}),
                                                     json.dumps(resource_node([EXTERNAL], "embedded-resource-block"))]},
                 {"type": "Array", "items": {"type": "ResourceLink"}},
                 {"type": "Array", "items": {"type": "Link", "link_type": "Asset",
                                             "validations": [json.dumps({"linkContentType": ["article"]})]}}]
        items.extend([
            {"type": "Text", "items": {"type": "Symbol", "validations": ['{"unique":true}']}},
            {"type": "Array", "items": {"type": "Integer", "validations": ['{"unique":true}']}},
        ])
        source = 'resource "contentful_content_type" "example" { fields = ' + json.dumps(items) + ' }'
        self.assertIssues(self.lint(source), [
            (1, WARNING, "fields[3].validations[0].enabledNodeTypes[0] contributes to more than three cross-space reference fields on this Content Type"),
            (1, ERROR, "fields[5].items.validations[0].linkContentType requires a Link to Entry (link_type is Asset)"),
            (1, ERROR, "fields[6].items.validations requires an enclosing Array field"),
            (1, WARNING, "fields[7].items.validations is on an item type outside Contentful's documented Symbol, Link and ResourceLink array items")])

    def test_partial_local_and_duplicates(self):
        source = '''variable "unknown_json" {}
locals {
  fields = [{type = "Symbol", validations = [var.unknown_json, "{\\"unique\\":true}", "{\\"unique\\":true}"]}]
}
resource "contentful_content_type" "model" {
  fields = local.fields
}'''
        self.assertIssues(self.lint(source), [(3, WARNING, "fields[0].validations[2] duplicates validations[1]")], "model")


if __name__ == "__main__":
    unittest.main()
