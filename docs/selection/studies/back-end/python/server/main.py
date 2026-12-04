import asyncio
import os
from contextlib import asynccontextmanager

import uvicorn
from fastapi import FastAPI
from pydantic import BaseModel, Field


class Ping(BaseModel):
    """Health of the server."""

    status: str = Field(description='Always "ok" while the server is running.')


async def background_task(period: float) -> None:
    while True:
        print("background: tick", flush=True)
        await asyncio.sleep(period)


@asynccontextmanager
async def lifespan(app: FastAPI):
    task = asyncio.create_task(background_task(5))
    yield
    task.cancel()
    print("stopped", flush=True)


app = FastAPI(title="AREA spike", version="0.1.0", lifespan=lifespan)


@app.get("/ping", operation_id="ping", summary="Check the server is up")
async def ping() -> Ping:
    return Ping(status="ok")


if __name__ == "__main__":
    port = int(os.environ.get("PORT", "8080"))
    uvicorn.run(app, host="0.0.0.0", port=port)
