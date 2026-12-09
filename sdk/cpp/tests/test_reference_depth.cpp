#include "test_framework.hpp"
#include <anyvali/anyvali.hpp>

using namespace anyvali;
using json = nlohmann::json;

TEST("security: direct recursive ref is bounded") {
    json doc = {
        {"anyvaliVersion", "1.0"},
        {"schemaVersion", "1"},
        {"root", {{"kind", "ref"}, {"ref", "#/definitions/Self"}}},
        {"definitions", {
            {"Self", {{"kind", "ref"}, {"ref", "#/definitions/Self"}}}
        }},
        {"extensions", json::object()}
    };

    auto imported = import_schema(doc);
    auto result = parse_document(imported, json("anything"));
    ASSERT(!result.success);
}

TEST("security: bounded recursive tree still validates") {
    json doc = {
        {"anyvaliVersion", "1.0"},
        {"schemaVersion", "1"},
        {"root", {{"kind", "ref"}, {"ref", "#/definitions/Node"}}},
        {"definitions", {
            {"Node", {
                {"kind", "object"},
                {"properties", {
                    {"value", {{"kind", "int"}}},
                    {"children", {
                        {"kind", "array"},
                        {"items", {{"kind", "ref"}, {"ref", "#/definitions/Node"}}}
                    }}
                }},
                {"required", {"value", "children"}},
                {"unknownKeys", "reject"}
            }}
        }},
        {"extensions", json::object()}
    };

    auto imported = import_schema(doc);
    json tree = {
        {"value", 1},
        {"children", {
            {{"value", 2}, {"children", json::array()}}
        }}
    };
    ASSERT(parse_document(imported, tree).success);
}
