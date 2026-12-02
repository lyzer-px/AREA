from fastapi.testclient import TestClient

from main import app

client = TestClient(app)


def test_ping_returns_ok():
    response = client.get("/ping")
    assert response.status_code == 200
    assert response.content == b'{"status":"ok"}'


def test_spec_lists_ping():
    response = client.get("/openapi.json")
    assert response.status_code == 200

    spec = response.json()
    assert "/ping" in spec["paths"]
