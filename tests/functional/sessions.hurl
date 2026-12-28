# Sessions (UC-A3, UC-A5) on the whole stack, called as a client calls it (docs/development/testing.md).
# Run once the stack is up (docker compose up -d --build):
#   hurl --test --variable base_url=http://localhost:8080 --variable mail_url=http://localhost:8025 --variable web_url=http://localhost:8081 tests/functional/sessions.hurl
# web_url is AREA_PUBLIC_URL, the web client: the only Origin allowed to change data with the cookie.

# A name unique to this run: the start of a request id.
GET {{base_url}}/health
HTTP 200
[Captures]
run: header "X-Request-Id" regex /^([0-9a-f]{8})/


# An account, registered, with its confirmation link from Mailpit.
POST {{base_url}}/account
{
  "username": "s{{run}}",
  "email": "s{{run}}@example.com",
  "password": "correct horse battery staple"
}
HTTP 202

GET {{mail_url}}/api/v1/search
[QueryStringParams]
query: to:s{{run}}@example.com
HTTP 200
[Captures]
message_id: jsonpath "$.messages[0].ID"

GET {{mail_url}}/api/v1/message/{{message_id}}
HTTP 200
[Captures]
token: jsonpath "$.Text" regex /\/confirm\?token=([A-Za-z0-9_-]{43})/


# 3a: not confirmed yet. The state is told only after the right password.
POST {{base_url}}/sessions
{
  "username": "s{{run}}",
  "password": "correct horse battery staple"
}
HTTP 403
[Asserts]
jsonpath "$.code" == "account_not_confirmed"

POST {{base_url}}/account/confirm
{
  "token": "{{token}}"
}
HTTP 204


# 2a: a wrong password and an unknown username get the same answer.
POST {{base_url}}/sessions
{
  "username": "s{{run}}",
  "password": "wrong password, surely"
}
HTTP 401
[Asserts]
jsonpath "$.code" == "wrong_credentials"

POST {{base_url}}/sessions
{
  "username": "nobody{{run}}",
  "password": "correct horse battery staple"
}
HTTP 401
[Asserts]
jsonpath "$.code" == "wrong_credentials"


# The web client: the token in the cookie only, in another case of the username.
POST {{base_url}}/sessions
{
  "username": "S{{run}}",
  "password": "correct horse battery staple"
}
HTTP 201
[Asserts]
header "Location" == "/sessions/current"
cookie "area_session" exists
cookie "area_session[HttpOnly]" exists
cookie "area_session[Secure]" exists
cookie "area_session[SameSite]" == "Lax"
cookie "area_session[Path]" == "/"
jsonpath "$.session" not exists
jsonpath "$.user.username" == "s{{run}}"
jsonpath "$.user.role" == "user"


# The mobile app: the token in the body, no cookie.
POST {{base_url}}/sessions
{
  "username": "s{{run}}",
  "password": "correct horse battery staple",
  "client": "mobile"
}
HTTP 201
[Asserts]
header "Set-Cookie" not exists
jsonpath "$.session.token" matches /^[A-Za-z0-9_-]{43}$/
jsonpath "$.session.expires_at" endsWith "Z"
jsonpath "$.user.language" == "en"


# UC-A5: sign out the web session, with the cookie from the web sign-in above: another site cannot, the web client can.
DELETE {{base_url}}/sessions/current
Origin: https://evil.example
HTTP 403
[Asserts]
jsonpath "$.code" == "cross_site_request"

DELETE {{base_url}}/sessions/current
Origin: {{web_url}}
HTTP 204
[Asserts]
cookie "area_session[Max-Age]" == 0


# Sign out the mobile session. Its token then stops working.
POST {{base_url}}/sessions
{
  "username": "s{{run}}",
  "password": "correct horse battery staple",
  "client": "mobile"
}
HTTP 201
[Captures]
mobile_token: jsonpath "$.session.token"

DELETE {{base_url}}/sessions/current
Authorization: Bearer {{mobile_token}}
HTTP 204

DELETE {{base_url}}/sessions/current
Authorization: Bearer {{mobile_token}}
HTTP 401
[Asserts]
jsonpath "$.code" == "not_signed_in"
