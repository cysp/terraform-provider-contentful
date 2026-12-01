"""Run with python3 tflint/test_cli.py and TFLint on PATH."""
import json
import os
from pathlib import Path
import subprocess
import tempfile
import unittest


MODULE = Path(__file__).resolve().parent
ERROR = "contentful_field_validation"
ENTRY = {"type": "Contentful:Entry", "source": "crn:contentful:::content:spaces/other",
         "contentTypes": ["post"]}
EXTERNAL = {"type": "Shopify:Product"}


def resource_node(sources, name="resource-hyperlink"):
    return {"nodes": {name: {"validations": [{"size": {"min": 0}}],
                             "allowedResources": sources}}}


# The columns are the placements which activated in the CMA matrix.
FIELD_MATRIX = [
    ({"in": ["alpha"]}, {"Symbol", "Text", "Number", "Integer", "Symbol item"}),
    ({"size": {"min": 1}}, {"Symbol", "Text", "RichText", "Object", "Array", "Symbol item"}),
    ({"range": {"min": 0}}, {"Number", "Integer"}),
    ({"dateRange": {"min": "2020-01-01"}}, {"Date"}),
    ({"regexp": {"pattern": "abc"}}, {"Text", "Symbol", "Symbol item"}),
    ({"prohibitRegexp": {"pattern": "abc"}}, {"Text", "Symbol", "Symbol item"}),
    ({"unique": True}, {"Symbol", "Number", "Integer", "Symbol item"}),
    ({"assetFileSize": {"max": 1048576}}, {"Asset", "Asset item"}),
    ({"assetImageDimensions": {"width": {"min": 1}}}, {"Asset", "Asset item"}),
    ({"linkContentType": ["post"]}, {"Entry", "Entry item"}),
    ({"linkMimetypeGroup": ["image"]}, {"Asset", "Asset item"}),
    ({"enabledNodeTypes": ["heading-1"]}, {"RichText"}),
    ({"enabledMarks": ["bold"]}, {"RichText"}),
    ({"nodes": {"embedded-entry-block": [{"size": {"max": 4}}]}}, {"RichText"}),
]


# Each row supplies a field, its validation JSON and the expected diagnostic
# suffixes. Locations and TFLint's rule identity/severity are checked below.
CASES = [
    ("Symbol", {"size": {"min": None, "max": None, "extra": 3}},
     [(ERROR, ".size.extra is unsupported by the validation schema"),
      (ERROR, ".size requires a non-null min or max")]),
    ("Symbol", {"size": {"min": 1}, "sibling": 42},
     [(ERROR, ".sibling is unsupported by the validation schema")]),
    ("Symbol", {"regexp": {"pattern": "a", "flagz": "i"}},
     [(ERROR, '.regexp.flagz is unsupported by the validation schema. Did you mean "flags"?')]),
    ("Asset", {"assetImageDimensions": {"width": {"min": 1}, "depth": {"max": 5}}},
     [(ERROR, ".assetImageDimensions.depth is unsupported by the validation schema")]),
    ("RichText", resource_node([dict(ENTRY, unexpected=True)]),
     [(ERROR, ".nodes.resource-hyperlink.allowedResources[0].unexpected is unsupported by the validation schema")]),
    ("RichText", {"nodes": {"entry-hyperlink": [{"size": {"min": 1, "extraKey": True}}]}},
     [(ERROR, ".nodes.entry-hyperlink[0].size.extraKey is unsupported by the validation schema")]),
    ("Entry", {"linkContentType": "linkContentTyp", "message": "Allow linkContentTyp"}, []),
    ("RichText", resource_node([{"type": "NewIntegration:NewType"}]), []),
    ("Integer", {"in": [1, -2, 3.0]}, []),
    ("Integer", {"in": [0.5]}, []),
    ("Symbol", {"in": ["", "news", "news"]}, []),
    ("Text", {"in": [2]}, []),
    ("Number", {"in": [2.3]}, []),
    ("Symbol", {"in": ["v"] * 51}, []),
    ("Object", {"size": {"min": 0}}, []),
    ("RichText", {"size": {"max": 7}}, []),
    ("Array", {"size": {"min": "2"}}, [(ERROR, ".size.min must be a number or null")]),
    ("Text", {"size": {"min": "banana", "futureOption": True}}, [(ERROR, ".size.min must be a number or null"),
      (ERROR, ".size.futureOption is unsupported by the validation schema")]),
    ("Integer", {"range": {"min": -2.5, "max": None}}, []),
    ("Number", {"range": {"min": 4, "max": 3}}, [(ERROR, ".range has min greater than max")]),
    ("Date", {"dateRange": {"min": None, "max": None, "before": None, "after": "2015-11-06T09:45"}}, [(ERROR, ".dateRange requires a non-null min or max")]),
    ("Date", {"dateRange": {"min": "2015-11-06", "max": "2015-11-06T12:45:30.002+10:00"}}, []),
    ("Date", {"dateRange": {"min": "2020-02-30"}}, [(ERROR, ".dateRange.min must be a valid date")]),
    ("Date", {"dateRange": {"min": "2020-02-02", "max": "2020-02-01"}}, [(ERROR, ".dateRange has min later than max")]),
    ("Text", {"regexp": {"pattern": "^[a-z]+$", "flags": None}, "message": None}, []),
    ("Symbol", {"prohibitRegexp": {"pattern": "admin", "flags": "gimsu"}}, []),
    ("Symbol", {"regexp": {"pattern": 1}}, [(ERROR, ".regexp.pattern must be a string")]),
    ("Symbol", {"prohibitRegexp": {"flags": "i"}}, [(ERROR, ".prohibitRegexp requires pattern")]),
    ("Text", {"regexp": {"pattern": "a(?=b)"}}, []),
    ("Text", {"regexp": {"pattern": r"(a)\1"}}, []),
    ("Text", {"regexp": {"pattern": "(a+)+"}}, []),
    ("Text", {"regexp": {"pattern": r"\(\?=literal", "flags": "u"}}, []),
    ("Integer", {"unique": False, "message": ""}, []),
    ("Text", {"unique": True}, [(ERROR, ".unique is documented for Symbol, Integer, Number fields (this field is Text)")]),
    ("Symbol", {"unique": "nope"}, [(ERROR, ".unique must be a boolean")]),
    ("Entry", {"linkContentType": ["my_doc", "ID.2-3"]}, []),
    ("Entry", {"linkContentType": ["space/id"]}, []),
    ("Asset", {"linkContentType": ["post"]}, [(ERROR, ".linkContentType requires a Link to Entry (link_type is Asset)")]),
    ("Asset", {"linkMimetypeGroup": ["pdfdocument", "archive", "future-media"]}, [(ERROR, '.linkMimetypeGroup[2] has unsupported value "future-media"')]),
    ("Entry", {"linkMimetypeGroup": ["image"]}, [(ERROR, ".linkMimetypeGroup requires a Link to Asset (link_type is Entry)")]),
    ("Asset", {"assetFileSize": {"min": 0, "max": 1048576}}, []),
    ("Asset", {"assetFileSize": {"min": False}}, [(ERROR, ".assetFileSize.min must be a number or null")]),
    ("Asset", {"assetImageDimensions": {"width": {"min": None, "max": 400}}}, []),
    ("Asset", {"assetImageDimensions": {"height": []}}, [(ERROR, ".assetImageDimensions.height must be an object")]),
    ("RichText", {"enabledMarks": ["bold", "strikethrough", "subscript", "futureMark"]}, [(ERROR, '.enabledMarks[3] has unsupported value "futureMark"')]),
    ("RichText", {"enabledMarks": ["itlaic"]}, [(ERROR, '.enabledMarks[0] has unsupported value "itlaic". Did you mean "italic"?')]),
    ("RichText", {"enabledNodeTypes": ["text", "table", "paragraph", "blockquote", "quote", "table-row"]}, []),
    ("RichText", {"enabledNodeTypes": [None]}, [(ERROR, ".enabledNodeTypes[0] must be a supported name")]),
    ("RichText", {"nodes": {"entry-hyperlink": [{"linkContentType": ["doc"]}, {"size": {"min": None, "max": 2}, "message": None}],
                            "hyperlink": [{"size": {"min": 1}}]}}, []),
    ("RichText", {"nodes": {"embedded-asset-block": [{"linkContentType": []}]}},
     [(ERROR, ".nodes.embedded-asset-block[0].linkContentType must be a nonempty array")]),
    ("RichText", resource_node([ENTRY, EXTERNAL]), []),
    ("RichText", resource_node([EXTERNAL], "embedded-resource-inline"), []),
    ("RichText", resource_node([ENTRY], "embedded-resource-block"), []),
    ("RichText", resource_node([dict(ENTRY, source="bad")]),
     [(ERROR, ".nodes.resource-hyperlink.allowedResources[0].source must be a Contentful space or environment CRN")]),
    ("RichText", resource_node([dict(ENTRY, source="crn:contentful:::content:spaces/origin")]),
     []),
    ("RichText", resource_node([{"type": "Contentful:Entry", "source": ENTRY["source"]}]),
     [(ERROR, ".nodes.resource-hyperlink.allowedResources[0] requires contentTypes")]),
    ("RichText", resource_node([dict(ENTRY, contentTypes=[])]),
     [(ERROR, ".nodes.resource-hyperlink.allowedResources[0].contentTypes must contain at least one content type ID")]),
    ("RichText", resource_node([ENTRY, dict(ENTRY, source=ENTRY["source"] + "/environments/master")]),
     [(ERROR, ".nodes.resource-hyperlink.allowedResources[1] duplicates the Contentful source at index 0")]),
    ("RichText", resource_node([EXTERNAL, EXTERNAL]),
     []),
    ("RichText", resource_node([]), [(ERROR, ".nodes.resource-hyperlink.allowedResources must be a nonempty array")]),
    ("RichText", {"enabledNodeTypes": ["embedded-resource-block"]},
     [(ERROR, ".enabledNodeTypes[0] requires nodes.embedded-resource-block.allowedResources")]),
    ("Symbol", {"message": 9, "futureConstraint": True}, [(ERROR, ".message must be a string or null"),
      (ERROR, ".futureConstraint is unsupported by the validation schema")]),
    ("Symbol", {"size": {"max": 2}, "unique": True}, [(ERROR, " combines validation rules. Use a separate object for each rule")]),
    ("RichText", {"nodes": {"resource-hyperlink": {"validations": []}}},
     [(ERROR, ".nodes.resource-hyperlink requires allowedResources")]),
    ("RichText", {"nodes": {"resource-hyperlink": {"newResources": []}}},
     [(ERROR, ".nodes.resource-hyperlink.newResources is unsupported by the validation schema"),
      (ERROR, ".nodes.resource-hyperlink requires allowedResources")]),
    ("RichText", {"nodes": {"resource-hyperlink": {"allowedResources": [EXTERNAL],
                 "validations": [{"allowedResources": [EXTERNAL]}]}}},
     [(ERROR, ".nodes.resource-hyperlink.validations[0].allowedResources is unsupported by the validation schema")]),
    ("Date", {"dateRange": {"after": "2022-01-01", "before": "2021-12-31"}},
     [(ERROR, ".dateRange requires a non-null min or max")]),
    ("Entry", {"linkContentType": "not an ID!"}, []),
    ("Entry", {"linkContentType": [None]}, [(ERROR, ".linkContentType[0] must be a string")]),
    ("Entry", {"relationshipType": ["Composition"]},
     [(ERROR, ".relationshipType is unsupported by the validation schema")]),
    ("Asset", {"linkMimetypeGroup": "message"}, []),
    ("Asset", {"linkMimetypeGroup": ["image", None, 3]}, [(ERROR, ".linkMimetypeGroup[1] must be a supported name"), (ERROR, ".linkMimetypeGroup[2] must be a supported name")]),
    ("Asset", {"linkMimetypeGroup": []}, [(ERROR, ".linkMimetypeGroup must be a nonempty array")]),
    ("Number", {"in": ["a", None, 2.5]}, []),
    ("Symbol", {"in": []}, [(ERROR, ".in must be a nonempty array")]),
    ("Symbol", {"in": [True]}, [(ERROR, ".in[0] must be a number or string or null")]),
    ("Symbol", {"size": {"min": None}}, [(ERROR, ".size requires a non-null min or max")]),
    ("RichText", {"size": {"max": -1}}, [(ERROR, ".size.max must be a nonnegative whole number")]),
    ("Asset", {"assetFileSize": {"min": -1.5}}, []),
    ("Asset", {"assetImageDimensions": {"height": {}, "width": {"min": 3}}}, []),
    ("Asset", {"assetImageDimensions": {"height": {"max": None}}},
     [(ERROR, ".assetImageDimensions requires a non-null min or max in width or height")]),
    ("Date", {"dateRange": {"after": 123, "min": "2020"}}, []),
    ("Date", {"dateRange": {"max": 1660000000.5}}, []),
    ("Symbol", {"regexp": {"pattern": "a", "flags": "ii"}}, []),
    ("Text", {"prohibitRegexp": {"pattern": "a", "flags": "iq"}},
     [(ERROR, ".prohibitRegexp.flags contains an unsupported regex flag: q")]),
    ("Symbol", {"regexp": {"pattern": "["}},
     []),
    ("Symbol", {"present": True}, [(ERROR, ".present is unsupported by the validation schema")]),
    ("Entry", {"linkField": True}, [(ERROR, ".linkField is unsupported by the validation schema")]),
    ("Symbol", {"prohibitRegexp": {"pattern": ""}}, [(ERROR, ".prohibitRegexp.pattern must be a nonempty string")]),
    ("RichText", {"nodes": {"asset-hyperlink": [{"linkContentType": "book", "message": {}}]}}, []),
    ("RichText", {"nodes": {"asset-hyperlink": [{"linkMimetypeGroup": "image"}]}},
     [(ERROR, ".nodes.asset-hyperlink[0].linkMimetypeGroup is unsupported by the validation schema")]),
    ("RichText", {"nodes": {"paragraph": None}}, [(ERROR, ".nodes.paragraph must be an array")]),
    ("RichText", {"nodes": {"futureNode": [{"size": {"min": -1}}]}},
     [(ERROR, ".nodes.futureNode is unsupported by the validation schema")]),
    ("Symbol", {"message": None}, [(ERROR, " contains no validation rule")]),
    ("Array", {"linkContentType": ["article"]},
     [(ERROR, ".linkContentType is documented for Link fields (this field is Array)")]),
    ("Symbol", {"futureConstraint": {"min": "not a Contentful range"}},
     [(ERROR, ".futureConstraint is unsupported by the validation schema")]),
]


PROVIDER = "registry.terraform.io/cysp/contentful"
REQUIREMENT = '''terraform {
  required_providers {
    contentful = { source = "cysp/contentful" }
  }
}
'''


def object_type(**attributes):
    return ["object", attributes]


BOUNDS_TYPE = object_type(min="number", max="number")
NATIVE_TYPE = object_type(
    enabled_marks=["list", "string"], enabled_node_types=["list", "string"],
    link_mimetype_group=["list", "string"], link_mimetype_group_scalar="string",
    regexp=object_type(pattern="string", flags="string"), prohibit_regexp=object_type(pattern="string", flags="string"),
    size=BOUNDS_TYPE, link_content_type=["list", "string"], link_content_type_scalar="string",
    date_range=object_type(min_number="number", before_json="string"),
    nodes=object_type(entry_hyperlink=["list", object_type(link_content_type_scalar="string", message_json="string")],
                      embedded_resource_inline=object_type(
                          allowed_resources=["list", object_type(type="string", content_types=["list", "string"])],
                          validations=["list", object_type(size=BOUNDS_TYPE)])))
NATIVE_TYPE[1]["in"] = ["list", object_type(number="number", string="string")]


def export(field="string", item="string"):
    def attr(t):
        return {"type": t, "optional": True}

    owner = {key: attr("string") for key in ("id", "name", "type", "link_type")}
    nested = {"nesting_mode": "list", "attributes": {
        **owner, "validations": attr(["list", field]),
        "items": {"nested_type": {"nesting_mode": "single", "attributes": {**owner, "validations": attr(["list", item])}}},
        "tags": attr(["map", object_type(label="string")]),
        "metadata": attr("dynamic")}}
    return {"format_version": "1.0", "provider_schemas": {PROVIDER: {"resource_schemas": {
        "contentful_content_type": {"block": {"attributes": {"fields": {"nested_type": nested}, "space_id": attr("string")}}},
        "contentful_app_definition": {"block": {"attributes": {"fields": {"nested_type": nested}, "settings": attr(object_type(active="bool"))}}}
    }}}}


class FieldValidationCLI(unittest.TestCase):
    maxDiff = None

    @classmethod
    def setUpClass(cls):
        cls.install = tempfile.TemporaryDirectory()
        cls.addClassCleanup(cls.install.cleanup)
        cls.plugins = Path(cls.install.name) / "plugins"
        subprocess.run(["go", "install", "./cmd/tflint-ruleset-contentful"], cwd=MODULE,
                       env={**os.environ, "GOBIN": str(cls.plugins)}, check=True)

    def lint(self, source, *args, variables=None, filename="main.tf", schema=None, requirement=REQUIREMENT, extra_files=None):
        with tempfile.TemporaryDirectory() as directory:
            root = Path(directory)
            (root / ".tflint.hcl").write_text(
                'plugin "contentful" { enabled = true }\nplugin "terraform" { enabled = false }\n')
            (root / filename).write_text(source)
            (root / "versions.tf").write_text(requirement)
            for name, contents in (extra_files or {}).items():
                (root / name).write_text(contents)
            snapshot = root / "schema.json"
            snapshot.write_text(json.dumps(export() if schema is None else schema))
            if variables is not None:
                (root / "test.tfvars.json").write_text(json.dumps(variables))
                args = (*args, "--var-file=test.tfvars.json")
            run = subprocess.run(["tflint", "--format=json", *args], cwd=root,
                                 env={**os.environ, "TFLINT_PLUGIN_DIR": str(self.plugins), "TFLINT_CONTENTFUL_PROVIDER_SCHEMA": str(snapshot)},
                                 capture_output=True, text=True)
        self.assertIn(run.returncode, (0, 2), run.stderr + run.stdout)
        result = json.loads(run.stdout)
        self.assertEqual(result["errors"], [])
        self.assertEqual(run.returncode, 2 if result["issues"] else 0)
        return result["issues"]

    def assertIssues(self, issues, expected, resource="example", filename="main.tf"):
        actual = [(i["range"]["filename"], i["range"]["start"]["line"], i["rule"]["name"],
                   i["rule"]["severity"], i["message"]) for i in issues]
        self.assertCountEqual(actual, [(filename, line, rule, "error", f"contentful_content_type.{resource}.{msg}")
                                       for line, rule, msg in expected])

    def assertSourceTokens(self, source, issues, expected):
        lines = source.splitlines()
        tokens = []
        for issue in issues:
            start = issue["range"]["start"]
            end = issue["range"]["end"]
            self.assertEqual(start["line"], end["line"])
            tokens.append(lines[start["line"] - 1][start["column"] - 1:end["column"] - 1])
        self.assertCountEqual(tokens, expected)

    def test_installed_representation(self):
        source = """variable "ids" {}
resource "contentful_content_type" "example" {
  fields = [{ type="Array", validations=[{size={min=1}}], items={
    type="Link", link_type="Entry", validations=[jsonencode({linkContentType=var.ids})]
  }}]
}
"""
        self.assertIssues(self.lint(source, schema=export(NATIVE_TYPE, "string")), [])
        self.assertIssues(self.lint(source, schema=export("string", NATIVE_TYPE)), [
            (3, ERROR, "fields[0].validations[0] requires a JSON string containing a validation object; use jsonencode for an object expression"),
            (4, ERROR, "fields[0].items.validations[0] requires a native Terraform validation object; supply the object directly"),
        ])
        typed_string = source.replace("jsonencode({linkContentType=var.ids})", "tostring(var.ids)")
        self.assertIssues(self.lint(typed_string, schema=export(NATIVE_TYPE, NATIVE_TYPE)), [
            (4, ERROR, "fields[0].items.validations[0] requires a native Terraform validation object; supply the object directly"),
        ])
        heterogeneous = export()
        resource = heterogeneous["provider_schemas"][PROVIDER]["resource_schemas"]["contentful_content_type"]
        resource["block"]["attributes"]["fields"] = {"type": ["list", object_type(
            validations=["tuple", [NATIVE_TYPE, "string"]])]}
        source = '''resource "contentful_content_type" "example" {
  fields = [{validations=[{size={min=1}}, jsonencode({size={min="banana"}})]}]
}'''
        self.assertIssues(self.lint(source, schema=heterogeneous), [
            (2, ERROR, "fields[0].validations[1].size.min must be a number or null"),
        ])

    def test_null_validation_elements(self):
        source = """resource "contentful_content_type" "example" {
  fields = [
    {type="Array", validations=[null], items={type="Symbol", validations=[null]}},
    {type="Array", validations=null, items={type="Symbol", validations=null}},
    {type=null, metadata={whatever=null}}
  ]
}
"""
        for field in ("string", NATIVE_TYPE):
            for item in ("string", NATIVE_TYPE):
                issues = self.lint(source, schema=export(field, item))
                self.assertIssues(issues, [
                    (3, ERROR, "fields[0].validations[0] must be an object"),
                    (3, ERROR, "fields[0].items.validations[0] must be an object"),
                ])
                self.assertSourceTokens(source, issues, ["null","null"])

    def test_modelled_attributes_and_open_values(self):
        source = """variable "x" {}
resource "contentful_content_type" "example" {
  fields = [{ type="Array", tpe=var.x, items={ type="Symbol", typo=var.x },
    tags = { "x-arbitrary" = { label=12, stray=var.x }, custom={label=null} },
    metadata = { completely={free=var.x} }, validations = null
  }]
  fiels = var.x
  lifecycle { prevent_destroy = true }
}
resource "contentful_app_definition" "example" {
  settings = { active="true", unknown_option=true }
}
"""
        issues = self.lint(source)
        suffix = " is unsupported by the installed Contentful provider schema"
        self.assertIssues([i for i in issues if i["message"].startswith("contentful_content_type.")], [
            (3, ERROR, "fields[0].tpe" + suffix + '. Did you mean "type"?'),
            (3, ERROR, "fields[0].items.typo" + suffix + '. Did you mean "type"?'),
            (4, ERROR, "fields[0].tags.x-arbitrary.stray" + suffix),
            (7, ERROR, "fiels" + suffix + '. Did you mean "fields"?')
        ])
        self.assertSourceTokens(source, issues, ["tpe", "typo", "stray", "fiels", "unknown_option"])
        self.assertTrue(any(i["message"] == "contentful_app_definition.example.settings.unknown_option" + suffix for i in issues))

        future = export()
        attrs = future["provider_schemas"][PROVIDER]["resource_schemas"]["contentful_content_type"]["block"]["attributes"]
        attrs["fields"]["nested_type"]["attributes"]["future_key"] = {"type": "string"}
        new_source = 'resource "contentful_content_type" "example" { fields=[{future_key="ok"}] }'
        self.assertIssues(self.lint(new_source, schema=future), [])
        self.assertIssues(self.lint(new_source), [(1, ERROR, "fields[0].future_key" + suffix)])
        for config, detail in [
            ('fields=[{items="not an object"}]', "fields[0].items cannot be converted to object in the installed Contentful provider schema"),
            ('fields=[{tags={custom=false}}]', "fields[0].tags.custom cannot be converted to object in the installed Contentful provider schema")
        ]:
            self.assertIssues(self.lint('resource "contentful_content_type" "example" { '+config+' }'), [(1,ERROR,detail)])

    def test_provider_selection(self):
        requirement = REQUIREMENT.replace('contentful = { source = "cysp/contentful" }',
            'cms = { source = "registry.terraform.io/cysp/contentful", configuration_aliases=[cms.eu] }\n    contentful = {source="other/contentful"}')
        source = """resource "contentful_content_type" "foreign" { bogus=true }
resource "contentful_content_type" "example" {
  provider = cms.eu
  bogus = true
}
"""
        self.assertIssues(self.lint(source, requirement=requirement), [
            (4, ERROR, "bogus is unsupported by the installed Contentful provider schema")])
        self.assertIssues(self.lint(source, requirement="", schema={}), [])
        self.assertIssues(self.lint(source.splitlines()[0], requirement=requirement, schema={}), [])

    def test_effective_override_with_inherited_provider(self):
        requirement = REQUIREMENT.replace("contentful =", "catalog =")
        base = '''resource "contentful_content_type" "example" {
  provider = catalog.editing
  fields = [{ type = "Symbol", typo = true }]
}
'''
        override = '''resource "contentful_content_type" "example" {
  fields = [{type="Symbol"}]
}
'''
        files = {"change_override.tf": override}
        self.assertIssues(self.lint(base, requirement=requirement, extra_files=files), [])
        files["change_override.tf"] = override.replace('type="Symbol"', 'type="Symbol", typo=true')
        issues = self.lint(base.replace(", typo = true",""), requirement=requirement, extra_files=files)
        self.assertIssues(issues, [(2,ERROR,'fields[0].typo is unsupported by the installed Contentful provider schema. Did you mean "type"?')], filename="change_override.tf")
        self.assertSourceTokens(files["change_override.tf"],issues,["typo"])

    def test_schema_loader_root_and_modules(self):
        with tempfile.TemporaryDirectory() as directory:
            outer = Path(directory)
            root, child = outer / "root", outer / "root" / "child"
            child.mkdir(parents=True)
            (root / "versions.tf").write_text(REQUIREMENT.replace("contentful =", "cms ="))
            (root / "main.tf").write_text('''provider "cms" { alias = "eu" }
module "nested" {
  source = "./child"
  providers = { remote = cms.eu }
  fields = [{bogus = true}]
}
resource "contentful_content_type" "parent" {
  provider = cms.eu
  bogus = true
}
''')
            (child / "versions.tf").write_text(REQUIREMENT.replace("contentful =", "remote ="))
            (child / "main.tf").write_text('variable "fields" {}\nresource "contentful_content_type" "child" {\n provider=remote\n fields=var.fields\n}\n')
            (root / ".tflint.hcl").write_text('plugin "contentful" { enabled=true }\nplugin "terraform" { enabled=false }\n')
            (root / 'export.json').write_text(json.dumps(export()))
            cmd = outer / "terraform"
            cmd.write_text('#!/bin/sh\n[ "$*" = "providers schema -json" ] || exit 3\npwd >> "$LOG"\ncat export.json\n')
            cmd.chmod(0o755)
            log = outer / "calls"
            env = {**os.environ, "PATH": str(outer) + os.pathsep + os.environ["PATH"], "LOG": str(log), "TFLINT_PLUGIN_DIR": str(self.plugins)}
            env.pop("TFLINT_CONTENTFUL_PROVIDER_SCHEMA", None)
            args = ["tflint","--chdir=root","--call-module-type=local","--format=json"]
            def run():
                return subprocess.run(args, cwd=outer, env=env, text=True, capture_output=True)
            result = run()
            self.assertEqual(result.returncode, 2, result.stdout+result.stderr)
            findings = json.loads(result.stdout)["issues"]
            self.assertCountEqual([i["message"].split(".")[1] for i in findings], ["parent","child"])
            self.assertEqual([Path(d).resolve() for d in log.read_text().splitlines()], [root.resolve()])
            env["TFLINT_CONTENTFUL_PROVIDER_SCHEMA"] = "export.json"
            self.assertEqual(run().returncode, 2)
            self.assertEqual(len(log.read_text().splitlines()), 1)
            env["TFLINT_CONTENTFUL_PROVIDER_SCHEMA"] = "absent.json"
            failure = run()
            self.assertEqual(failure.returncode, 1)
            self.assertIn("absent.json", failure.stderr + failure.stdout)
            (root / "export.json").write_text("{}")
            env.pop("TFLINT_CONTENTFUL_PROVIDER_SCHEMA")
            failure = run()
            self.assertEqual(failure.returncode, 1)
            self.assertIn("decode Terraform provider schema", failure.stderr + failure.stdout)
            (root / "export.json").unlink()
            failure = run()
            self.assertEqual(failure.returncode, 1)
            self.assertIn("Initialize this root", failure.stderr + failure.stdout)

    def test_recursive_roots_select_their_own_export(self):
        with tempfile.TemporaryDirectory() as directory:
            outer = Path(directory)
            config = outer / ".tflint.hcl"
            config.write_text('plugin "contentful" { enabled=true }\nplugin "terraform" { enabled=false }\n')
            for name, typ in [("wire", "string"), ("native", NATIVE_TYPE)]:
                root = outer / name
                root.mkdir()
                (root / "versions.tf").write_text(REQUIREMENT)
                (root / "export.json").write_text(json.dumps(export(typ,typ)))
                (root / "main.tf").write_text('resource "contentful_content_type" "test" { fields=[{validations=[{size={min=1}}]}] }')
            result = subprocess.run(["tflint","--recursive","--config",str(config),"--format=json"],cwd=outer,
                env={**os.environ, "TFLINT_CONTENTFUL_PROVIDER_SCHEMA":"export.json", "TFLINT_PLUGIN_DIR":str(self.plugins)},text=True,capture_output=True)
            self.assertEqual(result.returncode, 2, result.stderr+result.stdout)
            issues = json.loads(result.stdout)["issues"]
            self.assertEqual(len(issues), 1)
            self.assertEqual(issues[0]["range"]["filename"], "wire/main.tf")
            self.assertIn("requires a JSON string", issues[0]["message"])

    def test_field_and_item_applicability(self):
        kinds = ["Symbol", "Text", "RichText", "Number", "Integer", "Object", "Boolean", "Date",
                 "Location", "Entry", "Asset", "ResourceLink"]
        kinds += [f"{k} item" for k in ("Symbol", "Entry", "Asset", "ResourceLink")]
        kinds += [f"Array of {k}" for k in ("Symbol", "Entry", "Asset", "ResourceLink")]
        def field_type(kind):
            return {"type": "Link", "link_type": kind} if kind in ("Entry", "Asset") else {"type": kind}

        lines = ['resource "contentful_content_type" "example" {', ' fields = [']
        expected = []
        for index, kind in enumerate(kinds):
            owner = field_type(kind.split()[0])
            field = owner
            if kind.endswith(" item"):
                field = {"type": "Array", "items": owner}
            elif kind.startswith("Array of "):
                field["items"] = field_type(kind.split()[-1])
            owner["validations"] = [json.dumps(rule) for rule, _ in FIELD_MATRIX]
            lines.append(json.dumps(field) + ",")
            for j, (rule, accepted) in enumerate(FIELD_MATRIX):
                if ("Array" if kind.startswith("Array of ") else kind) not in accepted:
                    path = f"fields[{index}]" + (".items" if kind.endswith(" item") else "")
                    expected.append((len(lines), "error", ERROR, f"{path}.validations[{j}].{next(iter(rule))}"))
        issues = self.lint("\n".join(lines + ["]", "}"]))
        self.assertCountEqual([(i["range"]["start"]["line"], i["rule"]["severity"], i["rule"]["name"],
                                i["message"].removeprefix("contentful_content_type.example.").split()[0])
                               for i in issues], expected)

    def test_resource_node_selectors(self):
        # The service accepted two of the 14 ordinary selectors on each
        # enabled resource node with a foreign Contentful source.
        lines = ['resource "contentful_content_type" "example" {', ' fields = [']
        expected = []
        for i, name in enumerate(("embedded-resource-block", "embedded-resource-inline", "resource-hyperlink")):
            config = resource_node([ENTRY], name)
            config["nodes"][name]["validations"] = [rule for rule, _ in FIELD_MATRIX]
            rules = [{"enabledNodeTypes": [name]}, config]
            lines.append(json.dumps({"type": "RichText", "validations": list(map(json.dumps, rules))}) + ",")
            for j, (rule, _) in enumerate(FIELD_MATRIX):
                key = next(iter(rule))
                if key in ("size", "linkContentType"):
                    continue
                path = f"fields[{i}].validations[1].nodes.{name}.validations[{j}].{key}"
                expected.append((len(lines), ERROR, f"{path} is unsupported by the validation schema"))
        self.assertIssues(self.lint("\n".join(lines + ["]", "}"])), expected)

    def test_pinned_structural_fixtures(self):
        package = "github.com/cysp/terraform-provider-contentful/schemas/fieldvalidation"
        directory = subprocess.check_output(["go", "list", "-f", "{{.Dir}}", package], cwd=MODULE, text=True)
        fixtures = json.loads((Path(directory.strip()) / "testdata/structural.json").read_text())
        for encoded in (False, True):
            lines = ['resource "contentful_content_type" "example" {', ' fields = [']
            for case in fixtures:
                # No owner type: the corpus specifies structural validity only.
                rule = json.dumps(case["data"])
                expr = f"jsonencode({rule})" if encoded else json.dumps(rule)
                lines.append(f"{{ validations = [{expr}] }},")
            issues = self.lint("\n".join(lines + ["]", "}"]))
            errors = {issue["range"]["start"]["line"] for issue in issues if issue["rule"]["severity"] == "error"}
            for line, case in enumerate(fixtures, start=3):
                with self.subTest(description=case["description"], jsonencode=encoded):
                    # Two structurally valid wire fixtures contain names outside the lint vocabulary.
                    if case["description"] in ("open formatting data", "open MIME data"):
                        found = [i for i in issues if i["range"]["start"]["line"] == line]
                        self.assertEqual(len(found), 3)
                        self.assertTrue(all("has unsupported value" in i["message"] or
                                            "must be a supported name" in i["message"] for i in found))
                    else:
                        self.assertEqual(line not in errors, case["valid"])
                    if case["description"].startswith("Portal "):
                        self.assertEqual([i for i in issues if i["range"]["start"]["line"] == line], [])

    def test_resource_node_contract(self):
        names = ["embedded-resource-block", "embedded-resource-inline", "resource-hyperlink"]
        lines, expected = [], []
        for name in names:
            enabled = {"enabledNodeTypes": [name]}
            config = resource_node([ENTRY], name)
            config["nodes"][name]["validations"] = [{"linkContentType": "post", "message": True}]
            local = resource_node([dict(ENTRY, source="crn:contentful:::content:spaces/origin")], name)
            for rules, suffix in [
                ([enabled, config], None),
                ([{"enabledNodeTypes": []}, local], None),
                ([enabled, local], f"[1].nodes.{name}.allowedResources[0].source must identify a different space from space_id"),
                ([enabled], f"[0].enabledNodeTypes[0] requires nodes.{name}.allowedResources"),
            ]:
                label = f"model{len(lines)}"
                field = {"type": "RichText", "validations": list(map(json.dumps, rules))}
                lines.extend([f'resource "contentful_content_type" "{label}" {{', ' space_id = "origin"',
                              ' fields = [' + json.dumps(field) + ']', '}'])
                if suffix:
                    expected.append((len(lines) - 1, ERROR, f"fields[0].validations{suffix}", label))
        issues = self.lint("\n".join(lines))
        self.assertEqual(len(issues), len(expected))
        for line, rule, msg, label in expected:
            self.assertIssues([i for i in issues if i["range"]["start"]["line"] == line],
                              [(line, rule, msg)], label)

    def test_closed_vocabulary_at_known_and_unknown_values(self):
        for native in (False, True):
            with self.subTest(native=native):
                mark, node, mime, scalar, regex = (
                    ("enabled_marks", "enabled_node_types", "link_mimetype_group", "link_mimetype_group_scalar", "prohibit_regexp")
                    if native else ("enabledMarks", "enabledNodeTypes", "linkMimetypeGroup", "linkMimetypeGroup", "prohibitRegexp"))
                def rule(selector, value):
                    obj = f"{{ {selector} = {value} }}"
                    return obj if native else f"jsonencode({obj})"
                source = "\n".join([
                    'variable "mark" { type = string }',
                    'resource "contentful_content_type" "example" {',
                    ' fields = [{type="RichText", validations=[',
                    rule(mark, '["italic", "itlaic", var.mark, "futureMark"]') + ',',
                    rule(node, '["quote", "text", "paragraph", "table-row", "futureNode"]'),
                    ']}, {type="Array", items={type="Link", link_type="Asset", validations=[',
                    rule(mime, '["message", "futureGroup"]') + ',',
                    rule(scalar, '"image/png"'),
                    ']}}, {type="Text", validations=[',
                    rule(regex, '{pattern="abc", flags="iz"}'),
                    ']}]', '}'])
                issues = self.lint(source, schema=export(NATIVE_TYPE, NATIVE_TYPE) if native else export())
                self.assertIssues(issues, [
                    (4, ERROR, f'fields[0].validations[0].{mark}[1] has unsupported value "itlaic". Did you mean "italic"?'),
                    (4, ERROR, f'fields[0].validations[0].{mark}[3] has unsupported value "futureMark"'),
                    (5, ERROR, f'fields[0].validations[1].{node}[4] has unsupported value "futureNode"'),
                    (7, ERROR, f'fields[1].items.validations[0].{mime}[1] has unsupported value "futureGroup"'),
                    (8, ERROR, f'fields[1].items.validations[1].{scalar} has unsupported value "image/png"'),
                    (10, ERROR, f'fields[2].validations[0].{regex}.flags contains an unsupported regex flag: z'),
                ])
                self.assertSourceTokens(source, issues, ['"itlaic"', '"futureMark"', '"futureNode"', '"futureGroup"', '"image/png"', '"iz"'])

    def test_native_value_checks_follow_declared_selector_types(self):
        source = '''resource "contentful_content_type" "example" {
  fields = [{validations=[
    {enabled_marks=[true, null], enabled_node_types=null},
    {regexp={pattern=".", flags=23}},
    {link_content_type=["futureMark"]},
    {in=[{string="futureMark"}]}
  ]}]
}'''
        self.assertIssues(self.lint(source, schema=export(NATIVE_TYPE)), [
            (3, ERROR, "fields[0].validations[0].enabled_marks[0] must be a supported name"),
            (3, ERROR, "fields[0].validations[0].enabled_marks[1] must be a supported name"),
            (4, ERROR, "fields[0].validations[1].regexp.flags must contain only the supported regex flags g, i, m, s or u"),
        ])
        changed = object_type(enabled_marks=["list", "bool"], enabled_node_types="dynamic",
                              regexp=object_type(pattern="string", flags="number"),
                              link_content_type=["list", "string"])
        changed[1]["in"] = NATIVE_TYPE[1]["in"]
        self.assertIssues(self.lint(source, schema=export(changed)), [])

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
            (14, ERROR, 'fields[0].items.validations[1].link_content_type is unsupported by the validation schema. Did you mean "linkContentType"?'),
            (5, ERROR, "fields[1].validations[0].size.min must be a number or null"),
            (23, ERROR, "fields[1].validations[2].size.min must be a number or null"),
            (24, ERROR, "fields[1].validations[3].newConstraint is unsupported by the validation schema"),
        ]
        self.assertIssues(self.lint(source, variable), expected, "article")
        corrected = source.replace("link_content_type", "linkContentType").replace('"banana"', '3')
        corrected = corrected.replace("newConstraint", "size")
        self.assertIssues(self.lint(corrected, variables={"threshold": 3}), [])

    def test_partial_member_locations(self):
        source = """variable "v" {}
resource "contentful_content_type" "example" {
  fields = [{type = "RichText", validations = [
    jsonencode({ nodes = {
      entry-hyperlnk = var.v
      entry-hyperlink = [{
        size = { min = "banana", mx = var.v }
        stray = var.v
      }]
    } }),
    jsonencode({linkContentTyp = var.v})
  ]}]
}"""
        issues = self.lint(source)
        base = "fields[0].validations[0].nodes."
        self.assertIssues(issues, [
            (5, ERROR, base + 'entry-hyperlnk is unsupported by the validation schema. Did you mean "entry-hyperlink"?'),
            (7, ERROR, base + "entry-hyperlink[0].size.min must be a number or null"),
            (7, ERROR, base + "entry-hyperlink[0].size.mx is unsupported by the validation schema"),
            (8, ERROR, base + "entry-hyperlink[0].stray is unsupported by the validation schema"),
            (11, ERROR, 'fields[0].validations[1].linkContentTyp is unsupported by the validation schema. Did you mean "linkContentType"?'),
        ])
        self.assertSourceTokens(source, issues, ['entry-hyperlnk', '"banana"', 'mx', 'stray', 'linkContentTyp'])

    def test_unknown_inside_local_jsonencode(self):
        source = """variable "ids" { type = list(string) }
locals {
  encoded = jsonencode({ link_content_type = var.ids })
  fields  = [{ type = "Link", link_type = "Entry", validations = [local.encoded] }]
}
resource "contentful_content_type" "example" { fields = local.fields }
"""
        self.assertIssues(self.lint(source), [
            (3, ERROR, 'fields[0].validations[0].link_content_type is unsupported by the validation schema. Did you mean "linkContentType"?')])

    def test_native_validation_keys(self):
        source = """variable "limit" { type = number }
variable "key" { type = string }
locals {
  size_rule = {
    size = { max = 80, mx = var.limit }
    szie = var.limit
  }
}
resource "contentful_content_type" "example" {
  fields = [
    { type = "Text", validations = [local.size_rule] },
    { type = "Array", items = { type = "Symbol", validations = [
      { size = { (var.key) = var.limit, min = 1 }, stray = var.limit }
    ] } },
    { type = "Symbol", validations = [jsonencode({ link_content_type = var.limit })] }
  ]
}
"""
        field = "fields[0].validations[0]"
        item = "fields[1].items.validations[0]"
        expected = [
            (5, ERROR, field + ".size.mx is unsupported by the installed Contentful provider schema"),
            (6, ERROR, field + '.szie is unsupported by the installed Contentful provider schema. Did you mean "size"?'),
            (13, ERROR, item + ".stray is unsupported by the installed Contentful provider schema"),
            (15, ERROR, 'fields[2].validations[0] requires a native Terraform validation object; supply the object directly'),
        ]
        for variables in (None, {"key": "max"}, {"key": "misspelled"}):
            issues = self.lint(source, schema=export(NATIVE_TYPE, NATIVE_TYPE), variables=variables)
            dynamic = variables == {"key": "misspelled"}
            self.assertIssues(issues, expected + ([
                (13, ERROR, item + ".size.misspelled is unsupported by the installed Contentful provider schema")
            ] if dynamic else []))
            self.assertSourceTokens(source, issues, ["mx", "szie", "stray", "jsonencode({ link_content_type = var.limit })"] + (["(var.key)"] if dynamic else []))

    def test_evaluated_native_rules(self):
        source = """variable "rules" {}
resource "contentful_content_type" "example" {
  fields = [{ type = "Array", items = { type = "Symbol", validations = var.rules } }]
}
"""
        self.assertIssues(self.lint(source, schema=export(NATIVE_TYPE, NATIVE_TYPE)), [])
        self.assertIssues(self.lint(source, schema=export(NATIVE_TYPE, NATIVE_TYPE), variables={"rules": [{"size": {"max": 80}}]}), [])
        wider = {"rules": [{"size": {"max": 80, "other": 1}}]}
        issues = self.lint(source, schema=export(NATIVE_TYPE, NATIVE_TYPE), variables=wider)
        self.assertIssues(issues, [(3, ERROR, "fields[0].items.validations[0].size.other is unsupported by the installed Contentful provider schema")])
        self.assertSourceTokens(source, issues, ["var.rules"])
        typed = source.replace('variable "rules" {}', 'variable "rules" { type = list(object({ size = object({ max = number }) })) }')
        self.assertIssues(self.lint(typed, schema=export(NATIVE_TYPE, NATIVE_TYPE), variables=wider), [])

    def test_native_and_wire_vocabularies(self):
        source = """variable "ids" { type = list(string) }
resource "contentful_content_type" "example" {
  fields = [
    { type = "RichText", validations = [{ nodes = {
      entry_hyperlink = [{ link_content_type_scalar = "article", message_json = "true" }]
      entry-hyperlink = var.ids
      embedded_resource_inline = {
        allowed_resources = [{ type = "Example:Product", contentTypes = var.ids }]
        validations = [{ size = { max = 7, extra = var.ids } }]
      }
    } }] },
    { type = "Array", items = { type = "Link", link_type = "Entry", validations = [
      { link_content_type = var.ids, linkContentType = var.ids },
      { link_content_type_scalar = "article" }
    ] } },
    { type = "Date", validations = [{ date_range = { min_number = 0, before_json = "null" } }] },
    { type = "Number", validations = [{ in = [{ number = 3 }, { string = "n" }, {}] }] }
  ]
}
"""
        nodes = "fields[0].validations[0].nodes."
        base = " is unsupported by the installed Contentful provider schema"
        issues = self.lint(source, schema=export(NATIVE_TYPE, NATIVE_TYPE))
        self.assertIssues(issues, [
            (6, ERROR, nodes + 'entry-hyperlink' + base + '. Did you mean "entry_hyperlink"?'),
            (8, ERROR, nodes + 'embedded_resource_inline.allowed_resources[0].contentTypes' + base + '. Did you mean "content_types"?'),
            (9, ERROR, nodes + 'embedded_resource_inline.validations[0].size.extra' + base),
            (13, ERROR, 'fields[1].items.validations[0].linkContentType' + base + '. Did you mean "link_content_type"?')
        ])
        self.assertSourceTokens(source, issues, ["entry-hyperlink", "contentTypes", "extra", "linkContentType"])
        corrected = (source.replace('      entry-hyperlink = var.ids\n', '')
                     .replace(', contentTypes = var.ids', '').replace(', extra = var.ids', '')
                     .replace(', linkContentType = var.ids', ''))
        self.assertIssues(self.lint(corrected, schema=export(NATIVE_TYPE, NATIVE_TYPE)), [])

    def test_dynamic_member_names(self):
        source = """variable "key" { type = string }
variable "limit" { type = number }
resource "contentful_content_type" "example" {
  fields = [{ type="Text", validations=[jsonencode({size={
    (var.key) = var.limit
    max = 2
  }})] }]
}"""
        self.assertIssues(self.lint(source), [])
        self.assertIssues(self.lint(source, variables={"key": "min"}), [])
        issues = self.lint(source, variables={"key": "extra"})
        self.assertIssues(issues, [(5, ERROR, "fields[0].validations[0].size.extra is unsupported by the validation schema")])
        span = issues[0]["range"]
        self.assertEqual(source.splitlines()[4][span["start"]["column"] - 1:span["end"]["column"] - 1], "(var.key)")

    def test_unknown_resource_descriptor_type(self):
        source = """variable "resource_type" { type = string }
resource "contentful_content_type" "example" {
  fields = [{type = "RichText", validations = [jsonencode({nodes = {
    resource-hyperlink = {allowedResources = [{
      type = var.resource_type
      source = 7
      extra = var.resource_type
    }]}
  }})]}]
}"""
        path = "fields[0].validations[0].nodes.resource-hyperlink.allowedResources[0]"
        extra = (7, ERROR, path + ".extra is unsupported by the validation schema")
        self.assertIssues(self.lint(source), [(6, ERROR, path + ".source must be a string"), extra])
        self.assertIssues(self.lint(source, variables={"resource_type": "Example:Product"}), [
            (6, ERROR, path + ".source is unsupported by the validation schema"), extra])
        self.assertIssues(self.lint(source, variables={"resource_type": "Contentful:Entry"}), [
            (4, ERROR, path + " requires contentTypes"), (6, ERROR, path + ".source must be a string"), extra])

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

    def test_item_target_and_portal_limits(self):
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
            (1, ERROR, "fields[5].items.validations[0].linkContentType requires a Link to Entry (link_type is Asset)"),
            (1, ERROR, "fields[6].items.validations requires an enclosing Array field")])

    def test_repeated_validations_in_partial_local(self):
        source = '''variable "unknown_json" {}
locals {
  fields = [{type = "Symbol", validations = [var.unknown_json, "{\\"unique\\":true}", "{\\"unique\\":true}"]}]
}
resource "contentful_content_type" "model" {
  fields = local.fields
}'''
        self.assertIssues(self.lint(source), [], "model")


if __name__ == "__main__":
    unittest.main()
