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
    ("Symbol", {"in": ["v"] * 51}, [(WARNING, ".in exceeds the editor limit of 50 predefined values")]),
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
    ("Text", {"regexp": {"pattern": "a(?=b)"}}, [(WARNING, ".regexp.pattern uses lookaround, which Contentful's RE2JS engine does not support")]),
    ("Text", {"regexp": {"pattern": r"(a)\1"}}, [(WARNING, ".regexp.pattern uses a backreference, which Contentful's RE2JS engine does not support")]),
    ("Text", {"regexp": {"pattern": "(a+)+"}}, [(WARNING, ".regexp.pattern contains a nested quantifier restricted by Contentful's RE2JS guidance")]),
    ("Text", {"regexp": {"pattern": r"\(\?=literal", "flags": "u"}}, []),
    ("Integer", {"unique": False, "message": ""}, []),
    ("Text", {"unique": True}, [(ERROR, ".unique is documented for Symbol, Integer, Number fields (this field is Text)")]),
    ("Symbol", {"unique": "nope"}, [(ERROR, ".unique must be a boolean")]),
    ("Entry", {"linkContentType": ["my_doc", "ID.2-3"]}, []),
    ("Entry", {"linkContentType": ["space/id"]}, []),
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
    ("RichText", {"enabledNodeTypes": [None]}, []),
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
     [(ERROR, ".nodes.resource-hyperlink.allowedResources[1] duplicates the source or external type at index 0")]),
    ("RichText", resource_node([EXTERNAL, EXTERNAL]),
     [(WARNING, ".nodes.resource-hyperlink.allowedResources[1] duplicates the source or external type at index 0")]),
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
    ("Asset", {"linkMimetypeGroup": ["image", None, 3]}, []),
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
     [(WARNING, ".regexp.pattern has incomplete or unmatched regular expression syntax")]),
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


class FieldValidationCLI(unittest.TestCase):
    maxDiff = None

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

    def assertSourceTokens(self, source, issues, expected):
        lines = source.splitlines()
        tokens = []
        for issue in issues:
            start = issue["range"]["start"]
            end = issue["range"]["end"]
            self.assertEqual(start["line"], end["line"])
            tokens.append(lines[start["line"] - 1][start["column"] - 1:end["column"] - 1])
        self.assertCountEqual(tokens, expected)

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
            (5, ERROR, field + ".size.mx is unsupported by the native Terraform validation schema"),
            (6, ERROR, field + '.szie is unsupported by the native Terraform validation schema. Did you mean "size"?'),
            (13, ERROR, item + ".stray is unsupported by the native Terraform validation schema"),
            (15, ERROR, 'fields[2].validations[0].link_content_type is unsupported by the validation schema. Did you mean "linkContentType"?'),
        ]
        for variables in (None, {"key": "max"}, {"key": "misspelled"}):
            issues = self.lint(source, variables=variables)
            dynamic = variables == {"key": "misspelled"}
            self.assertIssues(issues, expected + ([
                (13, ERROR, item + ".size.misspelled is unsupported by the native Terraform validation schema")
            ] if dynamic else []))
            self.assertSourceTokens(source, issues, ["mx", "szie", "stray", "link_content_type"] + (["(var.key)"] if dynamic else []))

    def test_evaluated_native_rules(self):
        source = """variable "rules" {}
resource "contentful_content_type" "example" {
  fields = [{ type = "Array", items = { type = "Symbol", validations = var.rules } }]
}
"""
        self.assertIssues(self.lint(source), [])
        self.assertIssues(self.lint(source, variables={"rules": [{"size": {"max": 80}}]}), [])
        wider = {"rules": [{"size": {"max": 80, "other": 1}}]}
        issues = self.lint(source, variables=wider)
        self.assertIssues(issues, [(3, ERROR, "fields[0].items.validations[0].size.other is unsupported by the native Terraform validation schema")])
        self.assertSourceTokens(source, issues, ["var.rules"])
        typed = source.replace('variable "rules" {}', 'variable "rules" { type = list(object({ size = object({ max = number }) })) }')
        self.assertIssues(self.lint(typed, variables=wider), [])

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
      jsonencode({ linkContentType = var.ids })
    ] } },
    { type = "Date", validations = [{ date_range = { min_number = 0, before_json = "null" } }] },
    { type = "Number", validations = [{ in = [{ number = 3 }, { string = "n" }, {}] }] }
  ]
}
"""
        nodes = "fields[0].validations[0].nodes."
        base = " is unsupported by the native Terraform validation schema"
        issues = self.lint(source)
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
        self.assertIssues(self.lint(corrected), [])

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
        self.assertIssues(self.lint(source), [(3, WARNING, "fields[0].validations[2] duplicates validations[1], which Contentful migration disallows")], "model")


if __name__ == "__main__":
    unittest.main()
