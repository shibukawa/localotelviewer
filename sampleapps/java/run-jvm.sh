#!/usr/bin/env sh
set -eu

mkdir -p build/profiles
JAVA_TOOL_OPTIONS="${JAVA_TOOL_OPTIONS:-} -XX:StartFlightRecording=filename=build/profiles/micronaut-jvm.jfr,settings=profile,dumponexit=true"
export JAVA_TOOL_OPTIONS
exec ./gradlew run
