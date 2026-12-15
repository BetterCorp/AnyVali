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
}
