# Workflows (UC-W1, W3 to W5, W7) on the whole stack, called as a client calls it (docs/development/testing.md).
# Run once the stack is up (docker compose up -d --build):
#   hurl --test --variable base_url=http://localhost:8080 --variable mail_url=http://localhost:8025 --variable web_url=http://localhost:8081 tests/functional/workflows.hurl
# Hurl reads {{ }} as its variables, so these documents hold no key path: the Go tests check them.

# Signed out: workflows need a session.
GET {{base_url}}/workflows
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
  "username": "w{{run}}",
  "email": "w{{run}}@example.com",
  "password": "correct horse battery staple"
}
HTTP 202

GET {{mail_url}}/api/v1/search
[QueryStringParams]
query: to:w{{run}}@example.com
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
  "username": "w{{run}}",
  "password": "correct horse battery staple",
  "client": "mobile"
}
HTTP 201
[Captures]
bearer: jsonpath "$.session.token"



# The MVP workflow, Discord not connected: stored as a draft, disabled.
POST {{base_url}}/workflows
Authorization: Bearer {{bearer}}
{
  "version": 1,
  "name": "Saturday ping",
  "nodes": [
    {"id": "clock", "type": "trigger", "service": "timeblock", "action": "every",
     "fields": {"value": 1, "unit": "days", "time_zone": "Europe/Paris"}},
    {"id": "ping", "type": "reaction", "service": "discord", "reaction": "send_message",
     "fields": {"text": "Hello"}},
    {"id": "sat", "type": "condition", "match": "all",
     "tests": [{"value": "a", "operator": "is", "compare_to": "a"}]},
    {"id": "weekend", "type": "reaction", "service": "discord", "reaction": "send_message",
     "fields": {"text": "Weekend!"}}
  ],
  "connections": [
    {"from": "clock", "to": "ping"},
    {"from": "ping", "to": "sat"},
    {"from": "sat", "output": "then", "to": "weekend"}
  ]
}
HTTP 201
[Captures]
id: jsonpath "$.workflow.id"
[Asserts]
jsonpath "$.workflow.status" == "draft"
jsonpath "$.workflow.enabled" == false
jsonpath "$.workflow.missing[0].service" == "discord"
jsonpath "$.workflow.errors" count == 0

GET {{base_url}}/workflows/{{id}}
Authorization: Bearer {{bearer}}
HTTP 200
[Asserts]
jsonpath "$.workflow.definition.nodes" count == 4
jsonpath "$.workflow.definition.nodes[0].fields.value" == 1
jsonpath "$.workflow.status" == "draft"
jsonpath "$.workflow.missing[0].service" == "discord"

GET {{base_url}}/workflows
Authorization: Bearer {{bearer}}
HTTP 200
[Asserts]
jsonpath "$.workflows" count == 1
jsonpath "$.workflows[0].trigger" == "timeblock.every"
jsonpath "$.workflows[0].missing[0].service" == "discord"
jsonpath "$.workflows[0].notices" count == 0

# The second message emptied: a required field is missing too, still a draft.
PUT {{base_url}}/workflows/{{id}}
Authorization: Bearer {{bearer}}
{
  "version": 1,
  "name": "Saturday ping",
  "nodes": [
    {"id": "clock", "type": "trigger", "service": "timeblock", "action": "every",
     "fields": {"value": 1, "unit": "days", "time_zone": "Europe/Paris"}},
    {"id": "ping", "type": "reaction", "service": "discord", "reaction": "send_message",
     "fields": {"text": "Hello"}},
    {"id": "sat", "type": "condition", "match": "all",
     "tests": [{"value": "a", "operator": "is", "compare_to": "a"}]},
    {"id": "weekend", "type": "reaction", "service": "discord", "reaction": "send_message",
     "fields": {"text": ""}}
  ],
  "connections": [
    {"from": "clock", "to": "ping"},
    {"from": "ping", "to": "sat"},
    {"from": "sat", "output": "then", "to": "weekend"}
  ]
}
HTTP 200
[Asserts]
jsonpath "$.workflow.status" == "draft"
jsonpath "$.workflow.missing" count == 2

# A draft cannot be enabled (UC-W6 2a): the missing items come back as the problem's errors.
POST {{base_url}}/workflows/{{id}}/enable
Authorization: Bearer {{bearer}}
HTTP 422
[Asserts]
jsonpath "$.code" == "workflow_not_complete"
jsonpath "$.errors" count == 2

# Nor run by hand (UC-W11 2a).
POST {{base_url}}/workflows/{{id}}/run
Authorization: Bearer {{bearer}}
HTTP 422
[Asserts]
jsonpath "$.code" == "workflow_not_complete"

# Disabling a disabled workflow answers it unchanged.
POST {{base_url}}/workflows/{{id}}/disable
Authorization: Bearer {{bearer}}
HTTP 200
[Asserts]
jsonpath "$.workflow.enabled" == false

# A broken workflow is stored as invalid, and cannot be enabled either.
POST {{base_url}}/workflows
Authorization: Bearer {{bearer}}
{
  "version": 1,
  "name": "Broken",
  "nodes": [
    {"id": "clock", "type": "trigger", "service": "timeblock", "action": "every",
     "fields": {"value": 1, "unit": "weeks"}}
  ],
  "connections": []
}
HTTP 201
[Captures]
broken: jsonpath "$.workflow.id"
[Asserts]
jsonpath "$.workflow.status" == "invalid"

POST {{base_url}}/workflows/{{broken}}/enable
Authorization: Bearer {{bearer}}
HTTP 422
[Asserts]
jsonpath "$.code" == "workflow_not_complete"

DELETE {{base_url}}/workflows/{{broken}}
Authorization: Bearer {{bearer}}
HTTP 204

# A document the server cannot read: refused, nothing stored.
POST {{base_url}}/workflows
Authorization: Bearer {{bearer}}
{
  "version": 2,
  "name": "n",
  "nodes": [],
  "connections": []
}
HTTP 422
[Asserts]
jsonpath "$.code" == "invalid_input"

DELETE {{base_url}}/workflows/{{id}}
Authorization: Bearer {{bearer}}
HTTP 204

GET {{base_url}}/workflows/{{id}}
Authorization: Bearer {{bearer}}
HTTP 404
[Asserts]
jsonpath "$.code" == "not_found"
