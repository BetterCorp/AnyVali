#include <anyvali/anyvali.hpp>
#include <chrono>
#include <fstream>
#include <iostream>

int main() {
    using namespace std::chrono;
    using json = nlohmann::json;
    std::ifstream file("address.json");
    auto doc = anyvali::import_schema(json::parse(file));
    json good = {{"name","User"},{"city","Durban"},{"postcode","4001"},{"extra",true}};
    auto bad = good;
    bad["postcode"] = "X";
    if (!anyvali::parse_document(doc, good).success || anyvali::parse_document(doc, bad).success) return 1;
    for (int j = 0; j < 6; ++j) {
        int count = 0;
        auto start = steady_clock::now();
        for (int i = 0; i < 10000; ++i)
            count += anyvali::parse_document(doc, i % 2 ? bad : good).success;
        auto elapsed = steady_clock::now() - start;
        if (count != 5000) return 1;
        std::cout << "ns " << duration_cast<nanoseconds>(elapsed).count() << '\n';
    }
}
