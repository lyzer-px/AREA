# Accounts (UC-A1, UC-A2) on the whole stack, called as a client calls it (docs/development/testing.md).
# Run once the stack is up (docker compose up -d --build):
#   hurl --test --variable base_url=http://localhost:8080 --variable mail_url=http://localhost:8025 tests/functional/accounts.hurl

# A name unique to this run: the start of a request id.
GET {{base_url}}/health
HTTP 200
[Captures]
run: header "X-Request-Id" regex /^([0-9a-f]{8})/


# UC-A1: register. The account is created unconfirmed, and the confirmation email arrives in Mailpit.
POST {{base_url}}/account
{
  "username": "u{{run}}",
  "email": "u{{run}}@example.com",
  "password": "correct horse battery staple"
}
HTTP 202
[Asserts]
jsonpath "$.status" == "confirmation_sent"

GET {{mail_url}}/api/v1/search
[QueryStringParams]
query: to:u{{run}}@example.com
HTTP 200
[Captures]
message_id: jsonpath "$.messages[0].ID"
[Asserts]
jsonpath "$.messages_count" == 1
jsonpath "$.messages[0].Subject" == "Confirm your AREA account"

GET {{mail_url}}/api/v1/message/{{message_id}}
HTTP 200
[Captures]
token: jsonpath "$.Text" regex /\/confirm\?token=([A-Za-z0-9_-]{43})/


# 4b: the same email, in another case, gets the same answer, and creates nothing.
POST {{base_url}}/account
{
  "username": "v{{run}}",
  "email": "U{{run}}@EXAMPLE.com",
  "password": "correct horse battery staple"
}
HTTP 202
[Asserts]
jsonpath "$.status" == "confirmation_sent"


# 4a: the username is taken, in any case.
POST {{base_url}}/account
{
  "username": "U{{run}}",
  "email": "w{{run}}@example.com",
  "password": "correct horse battery staple"
}
HTTP 409
[Asserts]
jsonpath "$.code" == "username_taken"


# 4c: each wrong field, with its reason.
POST {{base_url}}/account
{
  "username": "ab",
  "email": "not-an-email",
  "password": "Password1234"
}
HTTP 422
[Asserts]
jsonpath "$.code" == "invalid_input"
jsonpath "$.errors[*].location" includes "body.username"
jsonpath "$.errors[*].location" includes "body.email"
jsonpath "$.errors[*].location" includes "body.password"
jsonpath "$.errors[?(@.location == 'body.password')].message" == "too_common"


# UC-A2: the link is never acted on by a GET (an email scanner opening it does nothing).
GET {{base_url}}/account/confirm?token={{token}}
HTTP 404


# UC-A2: the web client posts the token from the link: the account is confirmed.
POST {{base_url}}/account/confirm
{
  "token": "{{token}}"
}
HTTP 204


# 3b: the same link again: already confirmed, the client links to sign-in.
POST {{base_url}}/account/confirm
{
  "token": "{{token}}"
}
HTTP 409
[Asserts]
jsonpath "$.code" == "already_confirmed"


# 3c: an unknown token is refused, with no detail.
POST {{base_url}}/account/confirm
{
  "token": "AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA"
}
HTTP 422
[Asserts]
jsonpath "$.code" == "link_invalid"


# 3a: a new link: the same answer for a confirmed account and for an unknown email.
POST {{base_url}}/account/confirm/resend
{
  "email": "u{{run}}@example.com"
}
HTTP 202
[Asserts]
jsonpath "$.status" == "confirmation_sent"

POST {{base_url}}/account/confirm/resend
{
  "email": "nobody-{{run}}@example.com"
}
HTTP 202
[Asserts]
jsonpath "$.status" == "confirmation_sent"
