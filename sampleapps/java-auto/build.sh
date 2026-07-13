#!/usr/bin/env sh
set -eu

cd "$(dirname "$0")"
mkdir -p build/classes
javac --release 21 --add-modules jdk.httpserver -d build/classes src/SampleApp.java
jar --create --file build/java-auto-sample.jar --main-class SampleApp -C build/classes .
