# Run records (UC-W8, UC-W9) on the whole stack, called as a client calls it (docs/development/testing.md).
# Run once the stack is up (docker compose up -d --build):
#   hurl --test --variable base_url=http://localhost:8080 --variable mail_url=http://localhost:8025 --variable web_url=http://localhost:8081 tests/functional/runs.hurl
# A run by hand (UC-W11) gives a run to read; the Go tests check runs with Discord steps.

# Signed out: runs need a session.
GET {{base_url}}/runs/00000000-0000-0000-0000-000000000000
HTTP 401
[Asserts]
jsonpath "$.code" == "not_signed_in"


# A name unique to this run: the start of a request id.
GET {{base_url}}/health
HTTP 200
[Captures]
run: header "X-Request-Id" regex /^([0-9a-f]{8})/

# A confirmed account, signed in from the mobile app.
POST {{base_url}}/account
{
  "username": "r{{run}}",
  "email": "r{{run}}@example.com",
  "password": "correct horse battery staple"
}
HTTP 202

GET {{mail_url}}/api/v1/search
[QueryStringParams]
query: to:r{{run}}@example.com
HTTP 200
[Captures]
message_id: jsonpath "$.messages[0].ID"

GET {{mail_url}}/api/v1/message/{{message_id}}
HTTP 200
[Captures]
token: jsonpath "$.Text" regex /\/confirm\?token=([A-Za-z0-9_-]{43})/

POST {{base_url}}/account/confirm
{
  "token": "{{token}}"
}
HTTP 204

POST {{base_url}}/sessions
{
  "username": "r{{run}}",
  "password": "correct horse battery staple",
  "client": "mobile"
}
HTTP 201
[Captures]
bearer: jsonpath "$.session.token"


# A workflow that has never run: an empty history, and no next page.
POST {{base_url}}/workflows
Authorization: Bearer {{bearer}}
{
  "version": 1,
  "name": "Never run",
  "nodes": [
    {"id": "clock", "type": "trigger", "service": "timeblock", "action": "every", "fields": {"value": 1, "unit": "days"}}
  ],
  "connections": []
}
HTTP 201
[Captures]
id: jsonpath "$.workflow.id"

GET {{base_url}}/workflows/{{id}}/runs
Authorization: Bearer {{bearer}}
HTTP 200
[Asserts]
jsonpath "$.runs" count == 0
jsonpath "$.next_page" == null

# Run by hand, switched off (UC-W11): 202 with the run's id, then the run, once it has ended.
POST {{base_url}}/workflows/{{id}}/run
Authorization: Bearer {{bearer}}
HTTP 202
[Captures]
run_id: jsonpath "$.run_id"

GET {{base_url}}/runs/{{run_id}}
Authorization: Bearer {{bearer}}
[Options]
retry: 20
retry-interval: 250ms
HTTP 200
[Asserts]
jsonpath "$.run.outcome" == "succeeded"
jsonpath "$.run.triggered_by" == "Run by hand"
jsonpath "$.run.steps" count == 1
jsonpath "$.run.steps[0].node" == "clock"

GET {{base_url}}/workflows/{{id}}/runs
Authorization: Bearer {{bearer}}
HTTP 200
[Asserts]
jsonpath "$.runs" count == 1
jsonpath "$.runs[0].id" == "{{run_id}}"

GET {{base_url}}/workflows/{{id}}/runs?page=0
Authorization: Bearer {{bearer}}
HTTP 422
[Asserts]
jsonpath "$.code" == "invalid_input"

# The history outlives the workflow (RG26).
DELETE {{base_url}}/workflows/{{id}}
Authorization: Bearer {{bearer}}
HTTP 204

GET {{base_url}}/workflows/{{id}}/runs
Authorization: Bearer {{bearer}}
HTTP 200
[Asserts]
jsonpath "$.runs" count == 1


# A run that is not the user's, or does not exist, is not found.
GET {{base_url}}/runs/00000000-0000-0000-0000-000000000000
Authorization: Bearer {{bearer}}
HTTP 404
[Asserts]
jsonpath "$.code" == "not_found"

# AREA-316: two parallel branches, one with an if in an if. Conditions alone, so the run needs no service.
POST {{base_url}}/workflows
Authorization: Bearer {{bearer}}
{
  "version": 1,
  "name": "Branches",
  "nodes": [
    {"id": "clock", "type": "trigger", "service": "timeblock", "action": "every",
     "fields": {"value": 1, "unit": "days", "time_zone": "Europe/Paris"}},
    {"id": "outer", "type": "condition", "match": "all",
     "tests": [{"value": "a", "operator": "is", "compare_to": "a"}]},
    {"id": "inner", "type": "condition", "match": "all",
     "tests": [{"value": "a", "operator": "is", "compare_to": "b"}]},
    {"id": "skipped", "type": "condition", "match": "all",
     "tests": [{"value": "a", "operator": "is", "compare_to": "a"}]},
    {"id": "beside", "type": "condition", "match": "any",
     "tests": [{"value": "a", "operator": "is", "compare_to": "a"}]}
  ],
  "connections": [
    {"from": "clock", "to": "outer"},
    {"from": "outer", "output": "then", "to": "inner"},
    {"from": "inner", "output": "then", "to": "skipped"},
    {"from": "clock", "to": "beside"}
  ]
}
HTTP 201
[Captures]
branches: jsonpath "$.workflow.id"
[Asserts]
jsonpath "$.workflow.status" == "complete"

POST {{base_url}}/workflows/{{branches}}/run
Authorization: Bearer {{bearer}}
HTTP 202
[Captures]
branches_run: jsonpath "$.run_id"

GET {{base_url}}/runs/{{branches_run}}
Authorization: Bearer {{bearer}}
[Options]
retry: 20
retry-interval: 250ms
HTTP 200
[Asserts]
jsonpath "$.run.outcome" == "succeeded"
jsonpath "$.run.steps[?(@.node=='outer')].branch" == "then"
jsonpath "$.run.steps[?(@.node=='inner')].branch" == "else"
jsonpath "$.run.steps[?(@.node=='beside')].branch" == "then"
jsonpath "$.run.steps[?(@.node=='skipped')].outcome" == "not_run"

# A sleep makes its branch wait. It needs no account.
POST {{base_url}}/workflows
Authorization: Bearer {{bearer}}
{
  "version": 1,
  "name": "Sleep",
  "nodes": [
    {"id": "clock", "type": "trigger", "service": "timeblock", "action": "every",
     "fields": {"value": 1, "unit": "days"}},
    {"id": "pause", "type": "reaction", "service": "timeblock", "reaction": "sleep",
     "fields": {"value": 1, "unit": "seconds"}},
    {"id": "after", "type": "condition", "match": "all",
     "tests": [{"value": "a", "operator": "is", "compare_to": "a"}]}
  ],
  "connections": [{"from": "clock", "to": "pause"}, {"from": "pause", "to": "after"}]
}
HTTP 201
[Captures]
sleep: jsonpath "$.workflow.id"
[Asserts]
jsonpath "$.workflow.status" == "complete"

POST {{base_url}}/workflows/{{sleep}}/run
Authorization: Bearer {{bearer}}
HTTP 202
[Captures]
sleep_run: jsonpath "$.run_id"

GET {{base_url}}/runs/{{sleep_run}}
Authorization: Bearer {{bearer}}
[Options]
retry: 20
retry-interval: 250ms
HTTP 200
[Asserts]
jsonpath "$.run.outcome" == "succeeded"
jsonpath "$.run.steps[?(@.node=='pause')].outcome" == "succeeded"
jsonpath "$.run.steps[?(@.node=='after')].outcome" == "succeeded"
