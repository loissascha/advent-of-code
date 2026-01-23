#!/bin/bash
set -e

g++ -std=c++20 -Wall -Wextra -Wpedantic "$1" -o "${1%.cpp}"
