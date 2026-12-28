#!/usr/bin/env bash
# Each process emits six elapsed nanosecond totals for 10,000 alternating parses.
set -euo pipefail
cd "$(dirname "$0")"
sdk=../../sdk
mkdir -p ../results

run_sample() {
  case "$1" in
    js) node address.js ;;
    python) PYTHONPATH="$sdk/python/src" python3 address.py ;;
    php) php address.php ;;
    go) (cd "$sdk/go" && go run ../../benchmarks/portable/address.go) ;;
    csharp) dotnet run --project csharp --configuration Release ;;
    java) java -cp "$sdk/java/target/classes" Address.java ;;
    cpp)
      "${CXX:-c++}" -std=c++17 -O3 -I"$sdk/cpp/include" -I"$sdk/cpp/build/_deps/json-src/include" address.cpp -o ../results/address-cpp || return 1
      ../results/address-cpp ;;
    ruby) ruby -I "$sdk/ruby/lib" address.rb ;;
    dart) dart --packages="$sdk/dart/.dart_tool/package_config.json" address.dart ;;
    rust) cargo run --release --quiet --manifest-path rust/Cargo.toml ;;
    kotlin) gradle -q -p "$sdk/kotlin" --init-script "$PWD/kotlin/benchmark.gradle" portableAddress ;;
    *) echo "Unknown SDK $1" >&2; return 2 ;;
  esac
}

for language in "${@:?Specify one or more SDK names}"; do
  # Filter toolchain chatter. Count samples so partial runs cannot look valid.
  output=$(run_sample "$language") || { echo "$output" >&2; exit 1; }
  times=$(printf '%s\n' "$output" | awk '/^ns [0-9]+$/ { if (++n>1) print $2 } END { if(n!=6)exit 1 }' | sort -n) ||
    { echo "$output" >&2; exit 1; }
  printf '%s\n' "$times" | awk -v sdk="$language" 'NR==3 {printf "%s mixed address %.1f ns/parse\n",sdk,$1/10000}'
done
