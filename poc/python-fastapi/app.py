import os
from contextlib import asynccontextmanager

import asyncpg
from fastapi import FastAPI, Request
from fastapi.responses import JSONResponse
from pydantic import BaseModel

DSN = os.environ.get("DATABASE_URL", "postgresql://postgres@127.0.0.1:5433/poc")


class RowIn(BaseModel):
    name: str
    value: int


class RowOut(BaseModel):
    id: int
    name: str
    value: int


@asynccontextmanager
async def lifespan(app: FastAPI):
    app.state.pool = await asyncpg.create_pool(DSN, min_size=2, max_size=10)
    yield
    await app.state.pool.close()


app = FastAPI(lifespan=lifespan)


@app.post("/rows", status_code=201, response_model=RowOut)
async def create_row(body: RowIn, request: Request):
    row = await request.app.state.pool.fetchrow(
        "INSERT INTO poc_rows (name, value) VALUES ($1, $2) RETURNING id, name, value",
        body.name,
        body.value,
    )
    return RowOut(**dict(row))


@app.get("/rows/{row_id}", response_model=RowOut)
async def get_row(row_id: int, request: Request):
    row = await request.app.state.pool.fetchrow(
        "SELECT id, name, value FROM poc_rows WHERE id = $1", row_id
    )
    if row is None:
        return JSONResponse(status_code=404, content={"error": "not found"})
    return RowOut(**dict(row))
