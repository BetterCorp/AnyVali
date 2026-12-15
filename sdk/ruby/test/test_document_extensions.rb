# frozen_string_literal: true
require_relative "test_helper"

class TestDocumentExtensions < Minitest::Test
  def test_extension_criticality
    ["vendor", "ruby", "default"].each do |namespace|
      doc = { "root" => { "kind" => "string" }, "extensions" => {} }
      doc["extensions"][namespace] = { "_criticality" => "semantic" }
      error = assert_raises(AnyVali::ValidationError) { AnyVali::Interchange::Importer.import(doc) }
      assert_equal AnyVali::IssueCodes::UNSUPPORTED_EXTENSION, error.issues.first.code
      [nil, true, "unknown"].each do |invalid|
        doc["extensions"][namespace] = { "_criticality" => invalid }
        assert_raises(ArgumentError) { AnyVali::Interchange::Importer.import(doc) }
      end
      [{}, { "_criticality" => "informational" }].each do |extension|
        doc["extensions"][namespace] = extension
        assert AnyVali::Interchange::Importer.import(doc)
      end
      doc["extensions"][namespace] = "invalid"
      assert_raises(ArgumentError) { AnyVali::Interchange::Importer.import(doc) }
    end
  end
  def test_nested_semantic_extension_fails_closed
    doc = { "root" => { "kind" => "array", "items" => { "kind" => "string",
      "extensions" => { "vendor" => { "_criticality" => "semantic" } } } } }
    error = assert_raises(AnyVali::ValidationError) { AnyVali::Interchange::Importer.import(doc) }
    assert_equal AnyVali::IssueCodes::UNSUPPORTED_EXTENSION, error.issues.first.code
  end
end
