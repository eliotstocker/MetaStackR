#!/usr/bin/env bash

set -e

# MetaStackr Automated Test Runner & Code Coverage Enforcer
# Minimum required overall code coverage: 80%

MIN_COVERAGE=80.0
COVERAGE_OUT="coverage.out"
COVERAGE_HTML="coverage.html"

echo "===================================================="
echo "⚡ MetaStackr Test Runner & Coverage Analysis"
echo "===================================================="

# 1. Run all tests with coverage profiling
echo "🧪 Running unit tests and gathering statement coverage..."
go test -v -coverprofile="${COVERAGE_OUT}" ./cmd/... ./internal/...

if [ ! -f "${COVERAGE_OUT}" ]; then
    echo "❌ Error: Coverage profile ${COVERAGE_OUT} was not generated."
    exit 1
fi

# 2. Generate HTML report
go tool cover -html="${COVERAGE_OUT}" -o "${COVERAGE_HTML}"
echo "📊 Generated visual HTML coverage report: ${COVERAGE_HTML}"

# 3. Calculate per-package and total coverage
echo ""
echo "📈 Package Coverage Summary:"
echo "----------------------------------------------------"
go tool cover -func="${COVERAGE_OUT}" | grep -v "total:" | sort

TOTAL_LINE=$(go tool cover -func="${COVERAGE_OUT}" | grep "total:")
echo "----------------------------------------------------"
echo "${TOTAL_LINE}"
echo "----------------------------------------------------"

# Extract numerical total percentage (e.g., 84.5% -> 84.5)
TOTAL_PCT=$(echo "${TOTAL_LINE}" | awk '{print $NF}' | tr -d '%')

if [ -z "${TOTAL_PCT}" ]; then
    echo "❌ Error: Could not determine total coverage percentage."
    exit 1
fi

# Compare total percentage against MIN_COVERAGE
IS_ENOUGH=$(awk -v total="${TOTAL_PCT}" -v min="${MIN_COVERAGE}" 'BEGIN {if (total >= min) print "1"; else print "0"}')

if [ "${IS_ENOUGH}" -eq 1 ]; then
    echo "✅ PASSED: Total code coverage is ${TOTAL_PCT}% (minimum required: ${MIN_COVERAGE}%)."
    exit 0
else
    echo "❌ FAILED: Total code coverage is ${TOTAL_PCT}%, which is BELOW the minimum required ${MIN_COVERAGE}% threshold."
    exit 1
fi
