#!/usr/bin/env bash
set -euo pipefail

generator_version=v7.29.0
mobile_dir="$(cd "$(dirname "$0")/.." && pwd)"
spec="$(dirname "$mobile_dir")/server/openapi.yaml"
api_dir="$mobile_dir/api"

mkdir -p "$api_dir"
find "$api_dir" -mindepth 1 -maxdepth 1 ! -name .openapi-generator-ignore -exec rm -rf {} +

docker run --rm -u "$(id -u):$(id -g)" \
  -v "$spec:/spec/openapi.yaml:ro" \
  -v "$api_dir:/out" \
  "openapitools/openapi-generator-cli:$generator_version" generate \
  -i /spec/openapi.yaml -g dart-dio -o /out \
  --additional-properties=pubName=area_api

cd "$api_dir"
dart pub get
dart run build_runner build --delete-conflicting-outputs
dart format .
