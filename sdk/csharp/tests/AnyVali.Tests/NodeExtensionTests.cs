using AnyVali.Interchange;
using Xunit;

namespace AnyVali.Tests;

public class NodeExtensionTests
{
    [Fact]
    public void NestedSemanticExtensionFailsClosed()
    {
        var doc = new AnyValiDocument
        {
            AnyvaliVersion = "1.0", SchemaVersion = "1.1",
            Definitions = new(), Extensions = new(),
            Root = new Dictionary<string, object?>
            {
                ["kind"] = "array",
                ["items"] = new Dictionary<string, object?>
                {
                    ["kind"] = "string",
                    ["extensions"] = new Dictionary<string, object?>
                    {
                        ["vendor"] = new Dictionary<string, object?> { ["_criticality"] = "semantic" },
                    },
                },
            },
        };
        var error = Assert.Throws<ValidationError>(() => Importer.ImportSchema(doc));
        Assert.Equal(IssueCodes.UnsupportedExtension, error.Issues[0].Code);
    }

    [Theory]
    [InlineData(false, false)]
    [InlineData(true, false)]
    [InlineData(false, true)]
    [InlineData(true, true)]
    public void DefinitionSemanticExtensionsFailDuringImport(bool referenced, bool nested)
    {
        var unsupported = new Dictionary<string, object?>
        {
            ["kind"] = "string",
            ["extensions"] = new Dictionary<string, object?>
            {
                ["vendor"] = new Dictionary<string, object?> { ["_criticality"] = "semantic" },
            },
        };
        var doc = new AnyValiDocument
        {
            AnyvaliVersion = "1.0", SchemaVersion = "1.1", Extensions = new(),
            Root = referenced
                ? new() { ["kind"] = "ref", ["ref"] = "#/definitions/Contract" }
                : new() { ["kind"] = "string" },
            Definitions = new()
            {
                ["Contract"] = nested
                    ? new Dictionary<string, object?> { ["kind"] = "array", ["items"] = unsupported }
                    : unsupported,
            },
        };
        foreach (var source in new[] { doc, AnyValiDocument.FromJson(doc.ToJson()) })
        {
            var error = Assert.Throws<ValidationError>(() => Importer.ImportSchema(source));
            Assert.Equal(IssueCodes.UnsupportedExtension, Assert.Single(error.Issues).Code);
        }
    }

    [Theory]
    [InlineData(false)]
    [InlineData(true)]
    public void DefinitionPreflightKeepsRecursiveReferencesLazy(bool mutual)
    {
        var doc = AnyValiDocument.FromJson("""
            {"anyvaliVersion":"1.0","schemaVersion":"1.1","extensions":{},
             "root":{"kind":"ref","ref":"#/definitions/Node"},
             "definitions":{"Node":{"kind":"object","properties":{
               "name":{"kind":"string"},
               "child":{"kind":"ref","ref":"#/definitions/Node"}},"required":["name"]}}}
            """);
        if (mutual)
        {
            var node = (Dictionary<string, object?>)doc.Definitions["Node"]!;
            var properties = (Dictionary<string, object?>)node["properties"]!;
            properties["child"] = new Dictionary<string, object?> { ["kind"] = "ref", ["ref"] = "#/definitions/Link" };
            doc.Definitions["Link"] = new Dictionary<string, object?> { ["kind"] = "ref", ["ref"] = "#/definitions/Node" };
        }
        var schema = Importer.ImportSchema(doc);
        Assert.True(schema.SafeParse(new Dictionary<string, object?>
        {
            ["name"] = "parent", ["child"] = new Dictionary<string, object?> { ["name"] = "child" },
        }).Success);
        Assert.False(schema.SafeParse(new Dictionary<string, object?> { ["name"] = 42L }).Success);
    }
}
