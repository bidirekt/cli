setup_file() {
  if [[ -z "${BIDIREKT_BROKER_URL:-}" ]]; then
    echo "BIDIREKT_BROKER_URL is required" >&2
    return 1
  fi

  export RUN="$(date +%s)$$"
  export API="todo_api_$RUN" APP="todo_app_$RUN" PRODUCTION="production_$RUN"

  cp -R "$BATS_TEST_DIRNAME"/fixtures/openapi_provider/api_v1 "$BATS_TEST_DIRNAME"/fixtures/openapi_provider/api_v2 "$BATS_FILE_TMPDIR"/
  envsubst '$API' < "$BATS_TEST_DIRNAME"/fixtures/openapi_provider/app_v1.yaml > "$BATS_FILE_TMPDIR/app_v1.yaml"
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

@test "create participant todo_api" {
  run bidirekt create-participant "$API"
  assert_success
}

@test "create participant todo_app" {
  run bidirekt create-participant "$APP"
  assert_success
}

@test "publish todo_api v1 from its contracts folder holding openapi.json" {
  run bidirekt publish ./api_v1/contracts --participant "$API" --version v1
  assert_success
}

@test "publish todo_app v1 consuming todo_api in YAML" {
  run bidirekt publish ./app_v1.yaml --participant "$APP" --version v1
  assert_success
}

@test "todo_api v1 can be deployed to production" {
  run bidirekt can-i-deploy "$API" --version v1 --environment "$PRODUCTION"
  assert_success
}

@test "record todo_api v1 deployed to production" {
  run bidirekt record-deployment "$API" --version v1 --environment "$PRODUCTION"
  assert_success
}

@test "todo_app v1 can be deployed to production against the OpenAPI provider" {
  run bidirekt can-i-deploy "$APP" --version v1 --environment "$PRODUCTION"
  assert_success
  assert_output --partial "$APP v1 can be deployed to $PRODUCTION"
}

@test "record todo_app v1 deployed to production" {
  run bidirekt record-deployment "$APP" --version v1 --environment "$PRODUCTION"
  assert_success
}

@test "publish todo_api v2 (its OpenAPI drops completed from Todo)" {
  run bidirekt publish ./api_v2/contracts --participant "$API" --version v2
  assert_success
}

@test "todo_api v2 blocked: todo_app reads Todo.completed" {
  run bidirekt can-i-deploy "$API" --version v2 --environment "$PRODUCTION"
  assert_failure
  assert_output --partial "Todo.completed — $API doesn't provide it, but $APP reads it (2 places)
    → $API: provide it
    → $APP: stop reading it, or handle its absence in the code and mark it optional there
      · POST /todos response 201 at \"\$.completed\" ($APP: Todo.completed)
      · GET /todos/* response 200 at \"\$.completed\" ($APP: Todo.completed)"
}
