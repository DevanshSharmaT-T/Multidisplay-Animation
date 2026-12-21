# HTTP API

The server exposes a small JSON API under `/api/`. Everything else is served from the embedded `public/` directory.

All responses are JSON with `Cache-Control: no-store`. Request bodies are JSON objects; unknown fields are ignored.

## Types

### State

Returned by every endpoint except `/api/time`.

```json
{
  "taken": [
    { "slot": 1, "deviceId": "6f1c..." },
    { "slot": 3, "deviceId": "a92e..." }
  ],
  "total": 3,
  "maxSlots": 16,
  "serverTime": 1766336400000
}
```

| Field        | Type     | Meaning                                                            |
|--------------|----------|--------------------------------------------------------------------|
| `taken`      | array    | Held slots, sorted by slot number                                  |
| `total`      | int      | Highest held slot number (`0` when none). The flight spans 1..total |
| `maxSlots`   | int      | Largest slot number a device may claim (`MAX_SLOTS`)               |
| `serverTime` | int      | Server clock, Unix milliseconds                                    |
| `error`      | string   | Present only on error responses that also carry state              |

Slots whose holder has not sent a heartbeat for 15 seconds are dropped before any state is returned.

### Slot request

```json
{ "slot": 2, "deviceId": "6f1c..." }
```

`deviceId` is any non-empty string chosen by the client. The bundled page generates a fresh random id per page load.

## Endpoints

### `GET /api/time`

Returns the server clock only. Used for clock sync.

```json
{ "serverTime": 1766336400000 }
```

### `GET /api/state`

Returns the current [State](#state).

### `POST /api/claim`

Body: [Slot request](#slot-request).

Claims `slot` for `deviceId`. A device holds at most one slot, so a successful claim releases any other slot the device held.

| Status | Body                                              | When                                          |
|--------|---------------------------------------------------|-----------------------------------------------|
| 200    | State                                             | Claimed, or already held by this device       |
| 400    | `{"error": "invalid slot or deviceId"}`           | Empty `deviceId`, or `slot` outside 1..maxSlots |
| 409    | State with `"error": "slot already taken"`        | Another device holds the slot                 |

### `POST /api/heartbeat`

Body: [Slot request](#slot-request).

Keeps the device's hold on `slot` alive. Clients should call it well inside the 15 second stale window; the page sends one every 3 seconds.

| Status | Body                                  | When                                                          |
|--------|---------------------------------------|---------------------------------------------------------------|
| 200    | State                                 | Hold refreshed                                                |
| 200    | State                                 | Slot was free (went stale, or the server restarted) and is now held by this device again |
| 409    | State with `"error": "slot lost"`     | Another device holds the slot                                 |

### `POST /api/release`

Body: `{ "deviceId": "6f1c..." }`

Releases every slot held by `deviceId`. Always returns 200 with the State. The page calls this from **Change screen** and, via `navigator.sendBeacon`, when the tab is closed.

## Example

```sh
curl -s localhost:8080/api/state
curl -s -X POST localhost:8080/api/claim -d '{"slot":1,"deviceId":"test"}'
curl -s -X POST localhost:8080/api/heartbeat -d '{"slot":1,"deviceId":"test"}'
curl -s -X POST localhost:8080/api/release -d '{"deviceId":"test"}'
```
