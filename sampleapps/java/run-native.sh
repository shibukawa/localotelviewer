#!/usr/bin/env sh
set -eu

mkdir -p build/profiles
./gradlew nativeCompile
exec build/native/nativeCompile/micronaut-otel-sample \
  -XX:StartFlightRecording=filename=build/profiles/micronaut-native.jfr,settings=profile,dumponexit=true
