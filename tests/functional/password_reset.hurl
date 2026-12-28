# Password reset (UC-A6) on the whole stack, called as a client calls it (docs/development/testing.md).
# Run once the stack is up (docker compose up -d --build):
#   hurl --test --variable base_url=http://localhost:8080 --variable mail_url=http://localhost:8025 tests/functional/password_reset.hurl

# A name unique to this run: the start of a request id.
GET {{base_url}}/health
HTTP 200
[Captures]
run: header "X-Request-Id" regex /^([0-9a-f]{8})/


# A confirmed account, signed in on the mobile app.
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
confirm_id: jsonpath "$.messages[0].ID"

GET {{mail_url}}/api/v1/message/{{confirm_id}}
HTTP 200
[Captures]
confirm_token: jsonpath "$.Text" regex /\/confirm\?token=([A-Za-z0-9_-]{43})/

POST {{base_url}}/account/confirm
{
  "token": "{{confirm_token}}"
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
session: jsonpath "$.session.token"


# Steps 1 to 4: the same answer for the account's email and for an unknown one. Only the account gets an email,
# right after the confirmation email: each kind of email has its own limit.
POST {{base_url}}/password-reset
{
  "email": "r{{run}}@example.com"
}
HTTP 202
[Asserts]
jsonpath "$.status" == "reset_email_sent"

POST {{base_url}}/password-reset
{
  "email": "nobody{{run}}@example.com"
}
HTTP 202
[Asserts]
jsonpath "$.status" == "reset_email_sent"

GET {{mail_url}}/api/v1/search
[QueryStringParams]
query: to:nobody{{run}}@example.com
HTTP 200
[Asserts]
jsonpath "$.messages_count" == 0

GET {{mail_url}}/api/v1/search
[QueryStringParams]
query: to:r{{run}}@example.com subject:Reset
HTTP 200
[Captures]
reset_id: jsonpath "$.messages[0].ID"

# The email reminds the username, and links to the web client's reset page.
GET {{mail_url}}/api/v1/message/{{reset_id}}
HTTP 200
[Asserts]
jsonpath "$.Text" contains "Your username is: r{{run}}"
[Captures]
reset_token: jsonpath "$.Text" regex /\/reset-password\?token=([A-Za-z0-9_-]{43})/


# 7b: a password that breaks a rule is refused at its field, and the link stays usable.
POST {{base_url}}/password-reset/confirm
{
  "token": "{{reset_token}}",
  "new_password": "8 chars!"
}
HTTP 422
[Asserts]
jsonpath "$.code" == "invalid_input"
jsonpath "$.errors[0].location" == "body.new_password"
jsonpath "$.errors[0].message" == "too_short"

# Steps 5 to 7: the new password is set.
POST {{base_url}}/password-reset/confirm
{
  "token": "{{reset_token}}",
  "new_password": "a brand new long passphrase"
}
HTTP 204


# The session from before has ended (RG11).
DELETE {{base_url}}/sessions/current
Authorization: Bearer {{session}}
HTTP 401
[Asserts]
jsonpath "$.code" == "not_signed_in"

# Step 8: the old password fails, the new one signs in.
POST {{base_url}}/sessions
{
  "username": "r{{run}}",
  "password": "correct horse battery staple",
  "client": "mobile"
}
HTTP 401

POST {{base_url}}/sessions
{
  "username": "r{{run}}",
  "password": "a brand new long passphrase",
  "client": "mobile"
}
HTTP 201

# 7a: the link works once.
POST {{base_url}}/password-reset/confirm
{
  "token": "{{reset_token}}",
  "new_password": "yet another long passphrase"
}
HTTP 422
[Asserts]
jsonpath "$.code" == "link_invalid"
