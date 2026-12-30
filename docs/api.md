# Account gRPC API

The [proto file](../proto/account/v1/account.proto) defines `account.v1.AccountService`. The local server listens on `localhost:8080` with plaintext gRPC and no server reflection. Supply the proto to `grpcurl` as shown below.

| Method | Request fields | Successful response |
| --- | --- | --- |
| `CreateAccount` | `phone` | `AccountResponse` with generated UUID and nickname |
| `GetAccount` | `id` | `AccountResponse` with the current account |
| `UpdateNick` | `id`, `nick` | `AccountResponse` with the new nickname and refreshed `updatedAt` |
| `DeleteAccount` | `id` | `google.protobuf.Empty`, shown as `{}` |

## Try all four calls

Start the app with [`make run`](../readme.md). From the repository root, run these blocks in the same shell with `grpcurl` and `jq` installed. Choose a fresh phone and nickname on subsequent runs. This example uses a different phone from the quick start.

```sh
account_rpc() {
  grpcurl -plaintext -import-path proto -proto account/v1/account.proto \
    -d "$2" localhost:8080 "account.v1.AccountService/$1"
}

created=$(account_rpc CreateAccount '{"phone":"+15555550111"}')
echo "$created"
id=$(echo "$created" | jq -er '.account.id')
```

The following example shows the response shape. The shell variable `id` holds the UUID from your call.

```json
{
  "account": {
    "id": "b1c80567-5cb1-49a8-8fe3-66cf793e786f",
    "nick": "@ae2stvcarr",
    "phone": "+15555550111",
    "createdAt": "2026-12-30T07:02:27.471055Z",
    "updatedAt": "2026-12-30T07:02:27.471055Z"
  }
}
```

Read the same account and change its nickname. The first response matches the creation response. The second retains `id`, `phone` and `createdAt`, changes `nick` to `@demo_111` and advances `updatedAt`.

```sh
by_id=$(jq -cn --arg id "$id" '{id: $id}')
account_rpc GetAccount "$by_id"
account_rpc UpdateNick "$(jq -cn --arg id "$id" '{id: $id, nick: "@demo_111"}')"
```

The next call soft-deletes the example account and returns `{}`.

```sh
account_rpc DeleteAccount "$by_id"
```

These two commands intentionally return errors. The lookup returns `NotFound`. Reusing the phone returns `AlreadyExists` because the soft-deleted row still holds both unique values.

```sh
account_rpc GetAccount "$by_id"
account_rpc CreateAccount '{"phone":"+15555550111"}'
```

## Input and error rules

- `phone` and `nick` have surrounding whitespace trimmed. A phone starts with `+` and has 8–15 digits, with a nonzero first digit. Spaces or separators inside the number fail validation.
- A nickname starts with `@` followed by 2–30 ASCII letters, digits or underscores. Generated nicknames have ten lowercase letters or digits after `@`. The database enforces case-sensitive uniqueness.
- Use the returned UUID as `id`. Account timestamps are protobuf timestamps. The JSON output omits `deletedAt` for active accounts, and deleted accounts cannot be fetched.

| gRPC status | Cause |
| --- | --- |
| `InvalidArgument` | Invalid UUID, phone or nickname |
| `AlreadyExists` | Phone or nickname taken, or generated nickname retries exhausted |
| `NotFound` | Getting, updating or deleting an unknown or already deleted account |
| `Internal` | Unexpected service or database failure |

After editing the contract, regenerate the checked-in Go stubs with `make proto`. This requires `protoc`, `protoc-gen-go` and `protoc-gen-go-grpc`.
