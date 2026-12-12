# Copyright 2026 The DockForge Authors
#
# Licensed under the Apache License, Version 2.0 (the "License");
# you may not use this file except in compliance with the License.
# You may obtain a copy of the License at
#
#     http://www.apache.org/licenses/LICENSE-2.0
#
# Unless required by applicable law or agreed to in writing, software
# distributed under the License is distributed on an "AS IS" BASIS,
# WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
# See the License for the specific language governing permissions and
# limitations under the License.
#
# SPDX-License-Identifier: Apache-2.0

import asyncio

import websockets
from websockets.datastructures import Headers
from websockets.http11 import Response


async def handler(ws):
    async for message in ws:
        data = message if isinstance(message, bytes) else message.encode()
        await ws.send(b"echo:" + data)


def process_request(connection, request):
    if request.headers.get("Upgrade", "").lower() != "websocket":
        if request.path.split("?")[0] != "/":
            return Response(404, "Not Found", Headers(), b"")
        return Response(200, "OK", Headers([("Content-Type", "text/html")]), b"<h1>fake desktop</h1>")
    if request.path != "/websockify":
        return Response(404, "Not Found", Headers(), b"")


async def main():
    async with websockets.serve(handler, "127.0.0.1", 6901, process_request=process_request):
        await asyncio.Future()


asyncio.run(main())
