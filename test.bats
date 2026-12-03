#!/usr/bin/env bats

bats_require_minimum_version 1.5.0

export SYSTEM_NAME="$(uname -s | tr '[:upper:]' '[:lower:]')"
export BIN_NAME="build/$SYSTEM_NAME/docker-container-healthchecker-amd64"

setup_file() {
  make prebuild $BIN_NAME
  rm -f app.json >/dev/null || true
  docker rm -f dch-test-1 >/dev/null || true
  docker container run -d --platform linux/amd64 --name dch-test-1 dokku/test-app:1 /start web
}

teardown_file() {
  docker rm -f dch-test-1 >/dev/null || true
  rm -f app.json >/dev/null || true
  rm -f "$HOME/.docker/cli-plugins/docker-healthcheck"
  make clean
}

setup() {
  rm -f app.json >/dev/null || true
  mkdir -p "$HOME/.docker/cli-plugins"
  cp "$BIN_NAME" "$HOME/.docker/cli-plugins/docker-healthcheck"
}

teardown() {
  rm -f app.json >/dev/null || true
}

@test "[add] default" {
  run "$BIN_NAME" add web
  echo "output: $output"
  echo "status: $status"
  assert_success
  assert_output '{"healthchecks":{"web":[{"name":"default","type":"startup","uptime":1}]}}'

  run "$BIN_NAME" add
  echo "output: $output"
  echo "status: $status"
  assert_success
  assert_output '{"healthchecks":{"web":[{"name":"default","type":"startup","uptime":1}]}}'

  run "$BIN_NAME" add --name custom-check
  echo "output: $output"
  echo "status: $status"
  assert_success
  assert_output '{"healthchecks":{"web":[{"name":"custom-check","type":"startup","uptime":1}]}}'

  run "$BIN_NAME" add --app-json non-existing.json
  echo "output: $output"
  echo "status: $status"
  assert_success
  assert_output '{"healthchecks":{"web":[{"name":"default","type":"startup","uptime":1}]}}'
}

@test "[add] default in-place" {
  run "$BIN_NAME" add web --in-place
  echo "output: $output"
  echo "status: $status"
  assert_success
  assert_output_not_exists

  run cat app.json
  echo "output: $output"
  echo "status: $status"
  assert_success
  assert_output '{"healthchecks":{"web":[{"name":"default","type":"startup","uptime":1}]}}'
}

@test "[add] default in-place existing" {
  run "$BIN_NAME" add web --in-place
  echo "output: $output"
  echo "status: $status"
  assert_success
  assert_output_not_exists

  run cat app.json
  echo "output: $output"
  echo "status: $status"
  assert_success
  assert_output '{"healthchecks":{"web":[{"name":"default","type":"startup","uptime":1}]}}'

  run "$BIN_NAME" add web --if-empty --in-place
  echo "output: $output"
  echo "status: $status"
  assert_success
  assert_output_not_exists

  run cat app.json
  echo "output: $output"
  echo "status: $status"
  assert_success
  assert_output '{"healthchecks":{"web":[{"name":"default","type":"startup","uptime":1}]}}'

  run "$BIN_NAME" add web --in-place --uptime 2
  echo "output: $output"
  echo "status: $status"
  assert_success
  assert_output_not_exists

  run cat app.json
  echo "output: $output"
  echo "status: $status"
  assert_success
  assert_output '{"healthchecks":{"web":[{"name":"default","type":"startup","uptime":1},{"name":"default","type":"startup","uptime":2}]}}'

  run "$BIN_NAME" add web --if-empty --in-place --uptime 2
  echo "output: $output"
  echo "status: $status"
  assert_success
  assert_output_not_exists

  run cat app.json
  echo "output: $output"
  echo "status: $status"
  assert_success
  assert_output '{"healthchecks":{"web":[{"name":"default","type":"startup","uptime":1},{"name":"default","type":"startup","uptime":2}]}}'
}

@test "[add] default listening" {
  run "$BIN_NAME" add --listening-check
  echo "output: $output"
  echo "status: $status"
  assert_success
  assert_output '{"healthchecks":{"web":[{"listening":true,"name":"default","port":5000,"type":"startup"}]}}'
}

@test "[add] default warn-only" {
  run "$BIN_NAME" add --warn-only
  echo "output: $output"
  echo "status: $status"
  assert_success
  assert_output '{"healthchecks":{"web":[{"name":"default","type":"startup","uptime":1,"warn":true}]}}'
}

@test "[add] custom uptime" {
  run "$BIN_NAME" add --uptime 10
  echo "output: $output"
  echo "status: $status"
  assert_success
  assert_output '{"healthchecks":{"web":[{"name":"default","type":"startup","uptime":10}]}}'
}

@test "[add] custom process-type" {
  run "$BIN_NAME" add worker
  echo "output: $output"
  echo "status: $status"
  assert_success
  assert_output '{"healthchecks":{"worker":[{"name":"default","type":"startup","uptime":1}]}}'

  run "$BIN_NAME" add worker --uptime 10
  echo "output: $output"
  echo "status: $status"
  assert_success
  assert_output '{"healthchecks":{"worker":[{"name":"default","type":"startup","uptime":10}]}}'
}

@test "[add] existing" {
  echo '{"healthchecks":{"web":[{"name":"existing uptime check","type":"startup","uptime":5}]}}' >app.json

  run "$BIN_NAME" add --uptime 10
  echo "output: $output"
  echo "status: $status"
  assert_success
  assert_output '{"healthchecks":{"web":[{"name":"existing uptime check","type":"startup","uptime":5},{"name":"default","type":"startup","uptime":10}]}}'
}

@test "[add] existing if-empty" {
  echo '{"healthchecks":{"web":[{"name":"existing uptime check","type":"startup","uptime":5}]}}' >app.json
  run "$BIN_NAME" add --if-empty --uptime 10
  echo "output: $output"
  echo "status: $status"
  assert_success
  assert_output '{"healthchecks":{"web":[{"name":"existing uptime check","type":"startup","uptime":5}]}}'
}

@test "[check] uptime check" {
  echo '{"healthchecks":{"web":[{"name":"uptime check","type":"startup","uptime":5}]}}' >app.json

  run "$BIN_NAME" check dch-test-1
  echo "output: $output"
  echo "status: $status"
  assert_success
  assert_output_contains "Healthcheck succeeded name='uptime check'"
  assert_output_contains "Running healthcheck name='uptime check' type='uptime' uptime=5"
}

@test "[check] listening check" {
  echo '{"healthchecks":{"web":[{"name":"listening check","type":"startup","listening":true}]}}' >app.json

  run "$BIN_NAME" check dch-test-1
  echo "output: $output"
  echo "status: $status"
  assert_success
  assert_output_contains "Healthcheck succeeded name='listening check'"
  assert_output_contains "Running healthcheck name='listening check' attempts=3 port=5000 retries=2 timeout=5 type='listening' wait=5"
}

@test "[check] listening check error" {
  echo '{"healthchecks":{"web":[{"name":"listening check","type":"startup","listening":true,"port":5001}]}}' >app.json

  run "$BIN_NAME" check dch-test-1
  echo "output: $output"
  echo "status: $status"
  assert_failure
  assert_output_contains "Failure in name='listening check': container listening on expected IPv4 interface with an unexpected port: expected=5001 actual=5000"
  assert_output_contains "Running healthcheck name='listening check' attempts=3 port=5001 retries=2 timeout=5 type='listening' wait=5"
}

@test "[check] listening check error warn-only" {
  echo '{"healthchecks":{"web":[{"name":"listening check","type":"startup","listening":true,"port":5001,"warn":true}]}}' >app.json

  run "$BIN_NAME" check dch-test-1
  echo "output: $output"
  echo "status: $status"
  assert_success
  assert_output_contains "Failure in name='listening check': container listening on expected IPv4 interface with an unexpected port: expected=5001 actual=5000"
  assert_output_contains "Running healthcheck name='listening check' attempts=3 port=5001 retries=2 timeout=5 type='listening' wait=5"
}

@test "[check] path check" {
  echo '{"healthchecks":{"web":[{"name":"path check","type":"startup","path":"/"}]}}' >app.json

  run "$BIN_NAME" check dch-test-1
  echo "output: $output"
  echo "status: $status"
  assert_success
  assert_output_contains "Healthcheck succeeded name='path check'"
  assert_output_contains "Running healthcheck name='path check' delay=0 path='/' retries=2 timeout=5 type='path'"
}

@test "[check] path check delay" {
  echo '{"healthchecks":{"web":[{"name":"path check","type":"startup","path":"/", "initialDelay": 10}]}}' >app.json

  run "$BIN_NAME" check dch-test-1
  echo "output: $output"
  echo "status: $status"
  assert_success
  assert_output_contains "Healthcheck succeeded name='path check'"
  assert_output_contains "Running healthcheck name='path check' delay=10 path='/' retries=2 timeout=5 type='path'"
}

@test "[check] path check ip-address" {
  echo '{"healthchecks":{"web":[{"name":"path check","type":"startup","path":"/"}]}}' >app.json

  IP_ADDRESS="$(docker container inspect --format '{{range $v := .NetworkSettings.Networks}}{{printf "%s" $v.IPAddress}}{{end}}' dch-test-1)"

  run "$BIN_NAME" check dch-test-1 --ip-address "$IP_ADDRESS"
  echo "output: $output"
  echo "status: $status"
  assert_success
  assert_output_contains "Healthcheck succeeded name='path check'"
  assert_output_contains "Running healthcheck name='path check' delay=0 path='/' retries=2 timeout=5 type='path'"
}

@test "[check] command check" {
  echo '{"healthchecks":{"web":[{"command":["echo","hi"],"name":"command check","type":"startup"}]}}' >app.json

  run "$BIN_NAME" check dch-test-1
  echo "output: $output"
  echo "status: $status"
  assert_success
  assert_output_contains "Healthcheck succeeded name='command check'"
  assert_output_contains "Running healthcheck name='command check' attempts=3 command='\[echo hi\]' timeout=5 type='command' wait=5"
}

@test "[check] command check-error" {
  echo '{"healthchecks":{"web":[{"attempts":1,"command":["python3","-c","import sys; print(\"This is an error\"); sys.exit(1)"],"name":"command check","type":"startup","wait":0}]}}' >app.json

  run "$BIN_NAME" check dch-test-1
  echo "output: $output"
  echo "status: $status"
  assert_failure
  assert_output_contains "This is an error" 2
  assert_output_contains "Failure in name='command check': non-zero exit code 1"
}

@test "[convert] checks-root" {
  run "$BIN_NAME" convert tests/fixtures/checks-root.CHECKS
  echo "output: $output"
  echo "status: $status"
  assert_success
  assert_output '{"healthchecks":{"web":[{"attempts":2,"name":"check-1","path":"/","type":"startup"}]}}'
}

@test "[convert] hostname" {
  run "$BIN_NAME" convert tests/fixtures/hostname.CHECKS
  echo "output: $output"
  echo "status: $status"
  assert_success
  assert_output '{"healthchecks":{"web":[{"attempts":2,"content":"nodejs/express","httpHeaders":[{"name":"Host","value":"example.com"}],"name":"check-1","path":"/path","timeout":5,"type":"startup","wait":2}]}}'
}

@test "[convert] hostname-scheme" {
  run "$BIN_NAME" convert tests/fixtures/hostname-scheme.CHECKS
  echo "output: $output"
  echo "status: $status"
  assert_success
  assert_output '{"healthchecks":{"web":[{"attempts":2,"content":"nodejs/express","httpHeaders":[{"name":"Host","value":"example.com"}],"name":"check-1","path":"/path","scheme":"https","timeout":5,"type":"startup","wait":2}]}}'
}

@test "[convert] dockerfile-app-json-formations" {
  run "$BIN_NAME" convert tests/fixtures/dockerfile-app-json-formations.CHECKS
  echo "output: $output"
  echo "status: $status"
  assert_success
  assert_output '{"healthchecks":{"web":[{"attempts":2,"content":"nodejs/express","name":"check-1","path":"/","timeout":5,"type":"startup","wait":2}]}}'
}

@test "[convert] dockerfile-noexpose" {
  run "$BIN_NAME" convert tests/fixtures/dockerfile-noexpose.CHECKS
  echo "output: $output"
  echo "status: $status"
  assert_success
  assert_output '{"healthchecks":{"web":[{"attempts":2,"content":"Hello World!","name":"check-1","path":"/","timeout":5,"type":"startup","wait":2}]}}'
}

@test "[convert] dockerfile-procfile-bad" {
  run "$BIN_NAME" convert tests/fixtures/dockerfile-procfile-bad.CHECKS
  echo "output: $output"
  echo "status: $status"
  assert_success
  assert_output '{"healthchecks":{"web":[{"attempts":2,"content":"nodejs/express","name":"check-1","path":"/","timeout":5,"type":"startup","wait":2}]}}'
}

@test "[convert] dockerfile-procfile" {
  run "$BIN_NAME" convert tests/fixtures/dockerfile-procfile.CHECKS
  echo "output: $output"
  echo "status: $status"
  assert_success
  assert_output '{"healthchecks":{"web":[{"attempts":2,"content":"nodejs/express","name":"check-1","path":"/","timeout":5,"type":"startup","wait":2}]}}'
}

@test "[convert] dockerfile" {
  run "$BIN_NAME" convert tests/fixtures/dockerfile.CHECKS
  echo "output: $output"
  echo "status: $status"
  assert_success
  assert_output '{"healthchecks":{"web":[{"attempts":2,"content":"Hello World!","name":"check-1","path":"/","timeout":5,"type":"startup","wait":2}]}}'
}

@test "[convert] gitsubmodules" {
  run "$BIN_NAME" convert tests/fixtures/gitsubmodules.CHECKS
  echo "output: $output"
  echo "status: $status"
  assert_success
  assert_output '{"healthchecks":{"web":[{"content":"Hello","name":"check-1","path":"/","type":"startup"}]}}'
}

@test "[convert] go-fail-postdeploy" {
  run "$BIN_NAME" convert tests/fixtures/go-fail-postdeploy.CHECKS
  echo "output: $output"
  echo "status: $status"
  assert_success
  assert_output '{"healthchecks":{"web":[{"content":"go","name":"check-1","path":"/","type":"startup"}]}}'
}

@test "[convert] go-fail-predeploy" {
  run "$BIN_NAME" convert tests/fixtures/go-fail-predeploy.CHECKS
  echo "output: $output"
  echo "status: $status"
  assert_success
  assert_output '{"healthchecks":{"web":[{"content":"go","name":"check-1","path":"/","type":"startup"}]}}'
}

@test "[convert] go" {
  run "$BIN_NAME" convert tests/fixtures/go.CHECKS
  echo "output: $output"
  echo "status: $status"
  assert_success
  assert_output '{"healthchecks":{"web":[{"content":"go","name":"check-1","path":"/","type":"startup"}]}}'
}

@test "[convert] java" {
  run "$BIN_NAME" convert tests/fixtures/java.CHECKS
  echo "output: $output"
  echo "status: $status"
  assert_success
  assert_output '{"healthchecks":{"web":[{"content":"Hello from Java","name":"check-1","path":"/","type":"startup"}]}}'
}

@test "[convert] multi" {
  run "$BIN_NAME" convert tests/fixtures/multi.CHECKS
  echo "output: $output"
  echo "status: $status"
  assert_success
  assert_output '{"healthchecks":{"web":[{"content":"Heroku Multi Buildpack on Dokku","name":"check-1","path":"/","type":"startup"}]}}'
}

@test "[convert] nodejs-express-noappjson" {
  run "$BIN_NAME" convert tests/fixtures/nodejs-express-noappjson.CHECKS
  echo "output: $output"
  echo "status: $status"
  assert_success
  assert_output '{"healthchecks":{"web":[{"attempts":2,"content":"nodejs/express","name":"check-1","path":"/","timeout":5,"type":"startup","wait":2}]}}'
}

@test "[convert] nodejs-express-noprocfile" {
  run "$BIN_NAME" convert tests/fixtures/nodejs-express-noprocfile.CHECKS
  echo "output: $output"
  echo "status: $status"
  assert_success
  assert_output '{"healthchecks":{"web":[{"content":"nodejs/express","name":"check-1","path":"/","type":"startup"}]}}'
}

@test "[convert] php" {
  run "$BIN_NAME" convert tests/fixtures/php.CHECKS
  echo "output: $output"
  echo "status: $status"
  assert_success
  assert_output '{"healthchecks":{"web":[{"content":"\u003chtml\u003e\u003ch3\u003ephp\u003c/h3\u003e\u003c/html\u003e","name":"check-1","path":"/","type":"startup"}]}}'
}

@test "[convert] python-flask" {
  run "$BIN_NAME" convert tests/fixtures/python-flask.CHECKS
  echo "output: $output"
  echo "status: $status"
  assert_success
  assert_output '{"healthchecks":{"web":[{"content":"python/flask","name":"check-1","path":"/","type":"startup"}]}}'
}

@test "[convert] python" {
  run "$BIN_NAME" convert tests/fixtures/python.CHECKS
  echo "output: $output"
  echo "status: $status"
  assert_success
  assert_output '{"healthchecks":{"web":[{"attempts":2,"content":"python/http.server","name":"check-1","path":"/","timeout":7,"type":"startup","wait":2}]}}'
}

@test "[convert] ruby" {
  run "$BIN_NAME" convert tests/fixtures/ruby.CHECKS
  echo "output: $output"
  echo "status: $status"
  assert_success
  assert_output '{"healthchecks":{"web":[{"content":"Hello, world","name":"check-1","path":"/","type":"startup"}]}}'
}

@test "[convert] static" {
  run "$BIN_NAME" convert tests/fixtures/static.CHECKS
  echo "output: $output"
  echo "status: $status"
  assert_success
  assert_output '{"healthchecks":{"web":[{"content":"Static Page","name":"check-1","path":"/","type":"startup"}]}}'
}

@test "[convert] zombies" {
  run "$BIN_NAME" convert tests/fixtures/zombies-buildpack.CHECKS
  echo "output: $output"
  echo "status: $status"
  assert_success
  assert_output '{"healthchecks":{"web":[{"content":"go","name":"check-1","path":"/","type":"startup"}]}}'
}

@test "[convert] zombies-dockerfile-no-tini" {
  run "$BIN_NAME" convert tests/fixtures/zombies-dockerfile-no-tini.CHECKS
  echo "output: $output"
  echo "status: $status"
  assert_success
  assert_output '{"healthchecks":{"web":[{"content":"go","name":"check-1","path":"/","type":"startup"}]}}'
}

@test "[convert] zombies-dockerfile-tini" {
  run "$BIN_NAME" convert tests/fixtures/zombies-dockerfile-tini.CHECKS
  echo "output: $output"
  echo "status: $status"
  assert_success
  assert_output '{"healthchecks":{"web":[{"content":"go","name":"check-1","path":"/","type":"startup"}]}}'
}

@test "[exists] has healthchecks" {
  run /bin/bash -c "$BIN_NAME exists web --app-json tests/fixtures/app.json 2>&1"
  echo "output: $output"
  echo "status: $status"
  assert_success
}

@test "[exists] does not have healthcheck" {
  run /bin/bash -c "$BIN_NAME exists worker --app-json tests/fixtures/app.json 2>&1"
  echo "output: $output"
  echo "status: $status"
  assert_exit_status 1
  assert_output_contains "No healthchecks found in app.json for worker process type"
}

@test "[exists] empty app.json" {
  run /bin/bash -c "$BIN_NAME exists web --app-json tests/fixtures/empty.app.json 2>&1"
  echo "output: $output"
  echo "status: $status"
  assert_exit_status 1
  assert_output_contains "No healthchecks found in app.json for web process type"
}

@test "[plugin] docker-cli-plugin-metadata returns valid JSON" {
  run "$BIN_NAME" docker-cli-plugin-metadata
  echo "output: $output"
  echo "status: $status"
  assert_success

  run /bin/bash -c "'$BIN_NAME' docker-cli-plugin-metadata | jq -r .SchemaVersion"
  assert_success
  assert_output "0.1.0"

  run /bin/bash -c "'$BIN_NAME' docker-cli-plugin-metadata | jq -e '.Vendor != \"\"'"
  assert_success

  run /bin/bash -c "'$BIN_NAME' docker-cli-plugin-metadata | jq -e '.ShortDescription != \"\"'"
  assert_success
}

@test "[plugin] docker-cli-plugin-metadata is hidden from --help" {
  run /bin/bash -c "'$BIN_NAME' --help 2>&1"
  echo "output: $output"
  echo "status: $status"
  [[ "$output" != *"docker-cli-plugin-metadata"* ]] || flunk "expected --help not to list docker-cli-plugin-metadata"
}

@test "[plugin] docker healthcheck version" {
  run docker healthcheck version
  echo "output: $output"
  echo "status: $status"
  assert_success
  [[ -n "$output" ]] || flunk "expected non-empty version output"
}

@test "[plugin] docker healthcheck check" {
  echo '{"healthchecks":{"web":[{"name":"uptime check","type":"startup","uptime":5}]}}' >app.json

  run docker healthcheck check dch-test-1
  echo "output: $output"
  echo "status: $status"
  assert_success
  assert_output_contains "Healthcheck succeeded name='uptime check'"
}

@test "[plugin] direct invocation without prefix still works" {
  run "$BIN_NAME" version
  echo "output: $output"
  echo "status: $status"
  assert_success
}

@test "[cli] version" {
  run "$BIN_NAME" version
  echo "output: $output"
  echo "status: $status"
  assert_success
  [[ -n "$output" ]] || flunk "expected non-empty version output"
}

@test "[cli] --version" {
  run "$BIN_NAME" --version
  echo "output: $output"
  echo "status: $status"
  assert_success
  [[ -n "$output" ]] || flunk "expected non-empty version output"
}

@test "[cli] --help" {
  run "$BIN_NAME" --help
  echo "output: $output"
  echo "status: $status"
  assert_success
  for cmd in add check convert exists version; do
    [[ "$output" == *"  $cmd "* ]] || flunk "expected --help to list $cmd"
  done
}

@test "[cli] help check" {
  run "$BIN_NAME" help check
  echo "output: $output"
  echo "status: $status"
  assert_success
  [[ "$output" == *"<container-id>"* ]] || flunk "expected help for check"
}

@test "[cli] add --help" {
  run "$BIN_NAME" add --help
  echo "output: $output"
  echo "status: $status"
  assert_success
  for flag in --app-json --if-empty --in-place --listening-check --name --port --pretty --type --uptime --warn-only --quiet --no-color; do
    [[ "$output" == *"$flag "* ]] || flunk "expected add --help to list $flag"
  done
}

@test "[cli] check --help" {
  run "$BIN_NAME" check --help
  echo "output: $output"
  echo "status: $status"
  assert_success
  for flag in --app-json --header --ip-address --network --port --process-type --type --quiet --no-color; do
    [[ "$output" == *"$flag "* ]] || flunk "expected check --help to list $flag"
  done
}

@test "[cli] convert --help" {
  run "$BIN_NAME" convert --help
  echo "output: $output"
  echo "status: $status"
  assert_success
  for flag in --app-json --in-place --pretty --quiet --no-color; do
    [[ "$output" == *"$flag "* ]] || flunk "expected convert --help to list $flag"
  done
}

@test "[cli] exists --help" {
  run "$BIN_NAME" exists --help
  echo "output: $output"
  echo "status: $status"
  assert_success
  for flag in --app-json --quiet --no-color; do
    [[ "$output" == *"$flag "* ]] || flunk "expected exists --help to list $flag"
  done
}

@test "[cli] add accepts existing flags" {
  run "$BIN_NAME" add web --pretty --if-empty --listening-check --warn-only --name custom --type startup --port 5000 --uptime 2 --quiet --no-color --in-place --app-json tests/nonexistent/app.json
  echo "output: $output"
  echo "status: $status"
  assert_exit_status 1
  [[ "$output" == *"tests/nonexistent/app.json"* ]] || flunk "expected a missing file error"
}

@test "[cli] check accepts existing flags" {
  run "$BIN_NAME" check dch-test-1 --port 5000 --header 'Host: example.com' --type startup --ip-address 127.0.0.1 --network bridge --process-type web --quiet --no-color --app-json tests/nonexistent.json
  echo "output: $output"
  echo "status: $status"
  assert_exit_status 1
  [[ "$output" == *"tests/nonexistent.json"* ]] || flunk "expected a missing file error"
}

@test "[cli] convert accepts existing flags" {
  run "$BIN_NAME" convert tests/nonexistent.CHECKS --in-place --pretty --quiet --no-color --app-json app.json
  echo "output: $output"
  echo "status: $status"
  assert_exit_status 1
  [[ "$output" == *"tests/nonexistent.CHECKS"* ]] || flunk "expected a missing file error"
}

@test "[cli] exists accepts existing flags" {
  run "$BIN_NAME" exists worker --quiet --no-color --app-json tests/fixtures/app.json
  echo "output: $output"
  echo "status: $status"
  assert_exit_status 1
  assert_output_contains "No healthchecks found in app.json for worker process type"
}

@test "[cli] unknown flag" {
  run "$BIN_NAME" exists web --nonexistent-flag
  echo "output: $output"
  echo "status: $status"
  assert_exit_status 2
  [[ "$output" == *"unknown flag"* ]] || flunk "expected an unknown flag error"
}

@test "[cli] no arguments" {
  run "$BIN_NAME"
  echo "output: $output"
  echo "status: $status"
  assert_exit_status 2
  [[ "$output" == *"USAGE"* ]] || flunk "expected short help"
}

@test "[cli] unknown command" {
  run -127 "$BIN_NAME" nonexistent-command
  echo "output: $output"
  echo "status: $status"
  assert_exit_status 127
  [[ "$output" == *"Unknown command"* ]] || flunk "expected an unknown command error"
}

@test "[cli] FORCE_COLOR colors output" {
  FORCE_COLOR=1 run "$BIN_NAME" exists worker --app-json tests/fixtures/app.json
  echo "output: $output"
  echo "status: $status"
  assert_exit_status 1
  [[ "$output" == *$'\e['* ]] || flunk "expected colored output"
}

@test "[cli] --no-color disables colors" {
  FORCE_COLOR=1 run "$BIN_NAME" exists worker --no-color --app-json tests/fixtures/app.json
  echo "output: $output"
  echo "status: $status"
  assert_exit_status 1
  [[ "$output" != *$'\e['* ]] || flunk "expected no colors with --no-color after the command"

  FORCE_COLOR=1 run "$BIN_NAME" --no-color exists worker --app-json tests/fixtures/app.json
  echo "output: $output"
  echo "status: $status"
  assert_exit_status 1
  [[ "$output" != *$'\e['* ]] || flunk "expected no colors with --no-color before the command"

  FORCE_COLOR=1 NO_COLOR=1 run "$BIN_NAME" exists worker --app-json tests/fixtures/app.json
  echo "output: $output"
  echo "status: $status"
  assert_exit_status 1
  [[ "$output" != *$'\e['* ]] || flunk "expected no colors with NO_COLOR"
}

@test "[cli] check --quiet" {
  echo '{"healthchecks":{"web":[{"name":"uptime check","type":"startup","uptime":5}]}}' >app.json

  run "$BIN_NAME" check dch-test-1 --quiet
  echo "output: $output"
  echo "status: $status"
  assert_success
  [[ "$output" != *"Executing"* ]] || flunk "expected no header with --quiet"
  [[ "$output" != *"Running healthcheck"* ]] || flunk "expected no progress with --quiet"
  [[ "$output" != *"Healthcheck succeeded"* ]] || flunk "expected no info with --quiet"
}

@test "[cli] check exits with the failure count" {
  echo '{"healthchecks":{"web":[{"attempts":1,"command":["python3","-c","import sys; sys.exit(1)"],"name":"first","type":"startup","wait":0},{"attempts":1,"command":["python3","-c","import sys; sys.exit(1)"],"name":"second","type":"startup","wait":0}]}}' >app.json

  run "$BIN_NAME" check dch-test-1
  echo "output: $output"
  echo "status: $status"
  assert_exit_status 2
  assert_output_contains "Failure in name='first'"
  assert_output_contains "Failure in name='second'"
}

flunk() {
  {
    if [[ "$#" -eq 0 ]]; then
      cat -
    else
      echo "$*"
    fi
  }
  return 1
}

assert_equal() {
  if [[ "$1" != "$2" ]]; then
    {
      echo "expected: $1"
      echo "actual:   $2"
    } | flunk
  fi
}

assert_exit_status() {
  exit_status="$1"
  if [[ "$status" -ne "$exit_status" ]]; then
    {
      echo "expected exit status: $exit_status"
      echo "actual exit status:   $status"
    } | flunk
    flunk
  fi
}

assert_failure() {
  if [[ "$status" -eq 0 ]]; then
    flunk "expected failed exit status"
  elif [[ "$#" -gt 0 ]]; then
    assert_output "$1"
  fi
}

assert_success() {
  if [[ "$status" -ne 0 ]]; then
    flunk "command failed with exit status $status"
  elif [[ "$#" -gt 0 ]]; then
    assert_output "$1"
  fi
}

assert_output() {
  local expected
  if [[ $# -eq 0 ]]; then
    expected="$(cat -)"
  else
    expected="$1"
  fi
  assert_equal "$expected" "$output"
}

assert_output_contains() {
  local input="$output"
  local expected="$1"
  local count="${2:-1}"
  local found=0
  until [ "${input/$expected/}" = "$input" ]; do
    input="${input/$expected/}"
    found=$((found + 1))
  done
  assert_equal "$count" "$found"
}

assert_output_not_exists() {
  [[ -z "$output" ]] || flunk "expected no output, found some"
}
