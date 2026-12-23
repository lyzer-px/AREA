# The catalogue (UC-S1) on the whole stack, called as a client calls it (docs/development/testing.md).
# Run once the stack is up (docker compose up -d --build):
#   hurl --test --variable base_url=http://localhost:8080 --variable mail_url=http://localhost:8025 --variable web_url=http://localhost:8081 tests/functional/services.hurl

# Signed out: the catalogue needs a session.
GET {{base_url}}/services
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
  "username": "c{{run}}",
  "email": "c{{run}}@example.com",
  "password": "correct horse battery staple"
}
HTTP 202

GET {{mail_url}}/api/v1/search
[QueryStringParams]
query: to:c{{run}}@example.com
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
  "username": "c{{run}}",
  "password": "correct horse battery staple",
  "client": "mobile"
}
HTTP 201
[Captures]
bearer: jsonpath "$.session.token"


# The list: the time block, then Discord, each with only a summary of its Actions and REActions.
GET {{base_url}}/services
Authorization: Bearer {{bearer}}
HTTP 200
[Asserts]
jsonpath "$.services[0].id" == "timeblock"
jsonpath "$.services[0].enabled" == true
jsonpath "$.services[0].actions[0].id" == "every"
jsonpath "$.services[0].actions[0].fields" not exists
jsonpath "$.services[0].reactions[0].id" == "sleep"
jsonpath "$.services[1].id" == "discord"
jsonpath "$.services[1].reactions[0].id" == "send_message"
jsonpath "$.services[1].connection" == "none"
jsonpath "$.services[1].account_name" not exists

# One service, with its fields and published keys.
GET {{base_url}}/services/timeblock
Authorization: Bearer {{bearer}}
HTTP 200
[Asserts]
jsonpath "$.actions[0].detection" == "clock"
jsonpath "$.actions[0].fields[1].options" count == 5
jsonpath "$.actions[0].publishes[*].key" contains "weekday"
jsonpath "$.reactions[0].fields[1].options" count == 4

GET {{base_url}}/services/discord
Authorization: Bearer {{bearer}}
HTTP 200
[Asserts]
jsonpath "$.reactions[0].fields[0].name" == "text"
jsonpath "$.reactions[0].publishes[0].key" == "message_id"

GET {{base_url}}/services/nope
Authorization: Bearer {{bearer}}
HTTP 404
[Asserts]
jsonpath "$.code" == "not_found"


# Connections (UC-S2, UC-S3), whether or not Discord's client is set on this stack.
# Disconnecting a service never connected.
DELETE {{base_url}}/services/discord/connection
Authorization: Bearer {{bearer}}
HTTP 404
[Asserts]
jsonpath "$.code" == "not_found"

# A return from the service with no area_oauth cookie: back to the web client, nothing stored.
GET {{base_url}}/services/discord/callback
[QueryStringParams]
code: forged
state: forged
HTTP 302
[Asserts]
header "Location" == "{{web_url}}/services?error=connect_failed"
header "Set-Cookie" contains "area_oauth=;"
