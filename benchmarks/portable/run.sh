#!/usr/bin/env bash
set -euo pipefail
shopt -s inherit_errexit
cd "$(dirname "$0")"
sdk=../../sdk
mkdir -p ../results/deps

run_sample() {
  case "$1" in
    js) node address.js ;;
    python)
      python3 -m venv ../results/deps/python
      local python=../results/deps/python/bin/python
      "$python" -m pip install -q pydantic==2.12.5 jsonschema==4.25.1 >&2
      PYTHONPATH="$sdk/python/src" "$python" address.py ;;
    php)
      composer install --no-scripts --no-plugins --no-interaction >&2
      XDEBUG_MODE=off php address.php ;;
    go) go run -mod=readonly address.go ;;
    csharp) dotnet run --project csharp --configuration Release ;;
    java)
      mvn -q -B -f pom.xml dependency:build-classpath -Dmdep.outputFile="$PWD/../results/java-classpath" >&2
      java -cp "$sdk/java/target/classes:$(cat ../results/java-classpath)" Address.java ;;
    cpp)
      if [[ ! -d ../results/deps/usr/include/valijson && ! -d /usr/include/valijson ]]; then
        local deb=../results/deps/valijson.deb
        curl -fsSL --retry 3 -o "$deb" \
          https://archive.ubuntu.com/ubuntu/pool/universe/v/valijson/libvalijson-dev_1.0+repack-3_all.deb
        echo "586f0d3c79158a1eebc8dc1851ec6a15e449e1f630e945e63613615b881cc18f  $deb" | sha256sum -c - >&2
        dpkg-deb -x "$deb" ../results/deps
      fi
      "${CXX:-c++}" -std=c++17 -O3 -I"$sdk/cpp/include" -I"$sdk/cpp/build/_deps/json-src/include" \
        -I../results/deps/usr/include address.cpp -o ../results/address-cpp
      ../results/address-cpp ;;
    ruby)
      local gems="$PWD/../results/deps/gems"
      gem install --install-dir "$gems" --no-document json_schemer -v 2.5.0 >&2
      GEM_PATH="$gems:$(gem env gempath)" ruby -I "$sdk/ruby/lib" address.rb ;;
    dart)
      dart pub get >&2
      dart address.dart ;;
    rust) cargo run --release --quiet --manifest-path rust/Cargo.toml ;;
    kotlin) gradle -q -p "$sdk/kotlin" --init-script "$PWD/kotlin/benchmark.gradle" portableAddress ;;
    *) echo "Unknown SDK $1" >&2; return 2 ;;
  esac
}

for language in "${@:?Specify one or more SDK names}"; do
  output=$(run_sample "$language")
  python3 report.py "$language" <<< "$output"
done
