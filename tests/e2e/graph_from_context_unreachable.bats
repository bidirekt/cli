setup_file() {
  if [[ -z "${BIDIREKT_BROKER_URL:-}" ]]; then
    echo "BIDIREKT_BROKER_URL is required" >&2
    return 1
  fi

  export RUN="$(date +%s)$$"
  export API="petstore_api_$RUN" REVIEWS="petstore_reviews_$RUN" WEB="petstore_web_$RUN"
  export GRAPH="petstore_graph_$RUN" PRODUCTION="production_$RUN"

  for fixture in "$BATS_TEST_DIRNAME"/fixtures/graph_from_context_unreachable/*; do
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

@test "publish petstore_reviews v1" {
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

@test "publish petstore_web v1 (reads Pet.name through the graph)" {
  run bidirekt publish ./web_v1.yaml --participant "$WEB" --version v1
  assert_success
}

@test "petstore_web v1 can be deployed to production" {
  run bidirekt can-i-deploy "$WEB" --version v1 --environment "$PRODUCTION"
  assert_success
}

@test "record petstore_web v1 deployed to production" {
  run bidirekt record-deployment "$WEB" --version v1 --environment "$PRODUCTION"
  assert_success
}

@test "publish petstore_reviews v2 (Pet.summary reads the context review, which query pet never sets)" {
  run bidirekt publish ./graph.yaml ./reviews_v2.graphqls --participant "$REVIEWS" --version v2
  assert_success
}

@test "petstore_reviews v2 blocked: query pet reaches Pet.summary without the context its argument reads" {
  run bidirekt can-i-deploy "$REVIEWS" --version v2 --environment "$PRODUCTION"
  assert_failure
  assert_output --partial "$REVIEWS v2 cannot be deployed to $PRODUCTION

$WEB (v1, deployed):
  query pet
    - $REVIEWS (via $GRAPH) makes $GRAPH fail to compose in $PRODUCTION, and $WEB calls query pet
      query pet.summary can't be resolved: $REVIEWS v2 fills an argument of Pet.summary from the context review, which no type above it in the query sets
      → $REVIEWS: make $GRAPH compose
      deployed graph: /graphs/$GRAPH"
}

@test "validate the petstore_reviews v2 files: the same refusal, naming the local candidate" {
  run bidirekt validate ./graph.yaml ./reviews_v2.graphqls --participant "$REVIEWS" --environment "$PRODUCTION"
  assert_failure
  assert_output --partial "$REVIEWS local contract cannot be deployed to $PRODUCTION

$WEB (v1, deployed):
  query pet
    - $REVIEWS (via $GRAPH) makes $GRAPH fail to compose in $PRODUCTION, and $WEB calls query pet
      query pet.summary can't be resolved: $REVIEWS (local candidate) fills an argument of Pet.summary from the context review, which no type above it in the query sets
      → $REVIEWS: make $GRAPH compose
      deployed graph: /graphs/$GRAPH"
}
