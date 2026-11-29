setup_file() {
  if [[ -z "${BIDIREKT_BROKER_URL:-}" ]]; then
    echo "BIDIREKT_BROKER_URL is required" >&2
    return 1
  fi

  export RUN="$(date +%s)$$"
  export API="petstore_api_$RUN" REVIEWS="petstore_reviews_$RUN" WEB="petstore_web_$RUN"
  export GRAPH="petstore_graph_$RUN" PRODUCTION="production_$RUN"

  for fixture in "$BATS_TEST_DIRNAME"/fixtures/graph_field_removed/*; do
    envsubst '$GRAPH' < "$fixture" > "$BATS_FILE_TMPDIR/${fixture##*/}"
  done
}

setup() {
  bats_load_library bats-support
  bats_load_library bats-assert
  cd "$BATS_FILE_TMPDIR" || return 1
}

@test "create environment production" {
  run bidirekt create-environment "$PRODUCTION"
  assert_success
}

@test "create participant petstore_api" {
  run bidirekt create-participant "$API"
  assert_success
}

@test "create participant petstore_reviews" {
  run bidirekt create-participant "$REVIEWS"
  assert_success
}

@test "create participant petstore_web" {
  run bidirekt create-participant "$WEB"
  assert_success
}

@test "publish petstore_api v1" {
  run bidirekt publish ./graph.yaml ./api_v1.graphqls --participant "$API" --version v1
  assert_success
}

@test "petstore_api v1 can be deployed to production" {
  run bidirekt can-i-deploy "$API" --version v1 --environment "$PRODUCTION"
  assert_success
}

@test "record petstore_api v1 deployed to production" {
  run bidirekt record-deployment "$API" --version v1 --environment "$PRODUCTION"
  assert_success
}

@test "publish petstore_reviews v1 (declares Pet.age @external)" {
  run bidirekt publish ./graph.yaml ./reviews_v1.graphqls --participant "$REVIEWS" --version v1
  assert_success
}

@test "petstore_reviews v1 can be deployed to production" {
  run bidirekt can-i-deploy "$REVIEWS" --version v1 --environment "$PRODUCTION"
  assert_success
}

@test "record petstore_reviews v1 deployed to production" {
  run bidirekt record-deployment "$REVIEWS" --version v1 --environment "$PRODUCTION"
  assert_success
}

@test "publish petstore_web v1 (reads Pet.age and the entries of query report)" {
  run bidirekt publish ./web_v1.yaml --participant "$WEB" --version v1
  assert_success
}

@test "petstore_web v1 can be deployed to production" {
  run bidirekt can-i-deploy "$WEB" --version v1 --environment "$PRODUCTION"
  assert_success
  assert_output --partial "compared with: $GRAPH"
}

@test "record petstore_web v1 deployed to production" {
  run bidirekt record-deployment "$WEB" --version v1 --environment "$PRODUCTION"
  assert_success
}

@test "publish petstore_api v2 (drops Pet.age and hides Audit.entries with @inaccessible)" {
  run bidirekt publish ./graph.yaml ./api_v2.graphqls --participant "$API" --version v2
  assert_success
}

@test "petstore_api v2 blocked: the graph composes without Pet.age and query report, which petstore_web reads" {
  run bidirekt can-i-deploy "$API" --version v2 --environment "$PRODUCTION"
  assert_failure
  assert_output --partial "$API v2 cannot be deployed to $PRODUCTION

$WEB (v1, deployed):
  query report
    - $API (via $GRAPH) removed query report, but $WEB still calls it
      → $API: keep it until $WEB stops calling it
      → $WEB: stop calling it
  Pet.age — $API (via $GRAPH) doesn't provide it, but $WEB reads it
    → $API: provide it
    → $WEB: stop reading it there
      · query pet returns at \"\$.age\""
}

@test "validate the petstore_api v2 files: the same breaks" {
  run bidirekt validate ./graph.yaml ./api_v2.graphqls --participant "$API" --environment "$PRODUCTION"
  assert_failure
  assert_output --partial "$API local contract cannot be deployed to $PRODUCTION

$WEB (v1, deployed):
  query report
    - $API (via $GRAPH) removed query report, but $WEB still calls it
      → $API: keep it until $WEB stops calling it
      → $WEB: stop calling it
  Pet.age — $API (via $GRAPH) doesn't provide it, but $WEB reads it
    → $API: provide it
    → $WEB: stop reading it there
      · query pet returns at \"\$.age\""
}

@test "record petstore_api v2 deployed to production anyway" {
  run bidirekt record-deployment "$API" --version v2 --environment "$PRODUCTION"
  assert_success
}

@test "petstore_web v1 blocked: the graph provides neither Pet.age nor query report" {
  run bidirekt can-i-deploy "$WEB" --version v1 --environment "$PRODUCTION"
  assert_failure
  assert_output --partial "$WEB v1 cannot be deployed to $PRODUCTION

$GRAPH ($API v2 + $REVIEWS v1, deployed):
  query report
    - $WEB calls query report, but $GRAPH doesn't provide it
      → $WEB: stop calling it
      → $GRAPH: publish it
  Pet.age — $WEB reads it, but $GRAPH doesn't provide it
    → $WEB: stop reading it
    → $GRAPH: provide it
      · query pet returns at \"\$.age\""
}

@test "validate the petstore_web v1 contract: the same breaks" {
  run bidirekt validate ./web_v1.yaml --participant "$WEB" --environment "$PRODUCTION"
  assert_failure
  assert_output --partial "$WEB local contract cannot be deployed to $PRODUCTION

$GRAPH ($API v2 + $REVIEWS v1, deployed):
  query report
    - $WEB calls query report, but $GRAPH doesn't provide it
      → $WEB: stop calling it
      → $GRAPH: publish it
  Pet.age — $WEB reads it, but $GRAPH doesn't provide it
    → $WEB: stop reading it
    → $GRAPH: provide it
      · query pet returns at \"\$.age\""
}
