#include <anyvali/anyvali.hpp>
#include <valijson/adapters/nlohmann_json_adapter.hpp>
#include <valijson/schema_parser.hpp>
#include <valijson/validator.hpp>
#include <chrono>
#include <algorithm>
#include <functional>
#include <fstream>
#include <iostream>
#include <vector>

using json = nlohmann::json;

json load(const char* path) {
    std::ifstream file(path);
    return json::parse(file);
}

int main() {
    using namespace std::chrono;
    using Adapter = valijson::adapters::NlohmannJsonAdapter;
    const auto doc = anyvali::import_schema(load("address.json"));
    const auto cases = load("cases.json");
    valijson::Schema schema;
    const auto rules = load("address.schema.json");
    valijson::SchemaParser parser;
    parser.populateSchema(Adapter(rules), schema);
    valijson::Validator validator;
    using Check = std::function<bool(const json&)>;
    std::vector<std::pair<std::string, Check>> checks = {
        {"AnyVali", [&](const json& x){return anyvali::parse_document(doc, x).success;}},
        {"Valijson", [&](const json& x){return validator.validate(schema, Adapter(x), nullptr);}}
    };
    for (const auto& [name, valid] : checks) {
        for (size_t i=0; i<cases.size(); ++i)
            if (valid(cases[i]) != (i%2==0)) {
                std::cerr << name << " failed case " << i << '\n';
                return 1;
            }
    }
    const char* modes[] = {"valid", "invalid", "mixed"};
    const int expected[] = {5000, 0, 2500};
    for (int round=0; round<6; ++round) {
        for (const auto& [name, valid] : checks) {
            for (size_t m=0; m<3; ++m) {
                std::vector<const json*> batch;
                for (size_t i=0; i<cases.size(); ++i)
                    if (m==2 || i%2==m) batch.push_back(&cases[i]);
                int count=0;
                auto start = steady_clock::now();
                for (int i=0; i<5000; ++i) count += valid(*batch[i%batch.size()]);
                auto elapsed = steady_clock::now() - start;
                if (count != expected[m]) return 1;
                std::cout << "ns " << name << ' ' << modes[m] << ' '
                          << duration_cast<nanoseconds>(elapsed).count() << '\n';
            }
        }
        std::reverse(checks.begin(), checks.end());
    }
}
