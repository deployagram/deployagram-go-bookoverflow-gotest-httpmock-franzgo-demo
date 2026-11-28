# Deployagram Go BookOverflow Demo (gotest, httpmock, franz-go)

A Go HTTP service that asks ClassicBooks for a random book, publishes the suggestion to Kafka as an Avro message,
and answers with the book. It is the Go port of the Node.js BookOverflow demo. Its tests use the standard `testing`
package and testify, `httpmock` for the ClassicBooks stub, and the franz-go Kafka client. Each test runs against a
real Kafka broker and Confluent Schema Registry in Docker.

## What it does

`GET /BookOverflow/suggestion?email=...`:

| Situation              | Response                                                                     |
|------------------------|------------------------------------------------------------------------------|
| Valid request          | `200 OK` with the book. The suggestion is published to the topic first       |
| No `email` parameter   | `400 Bad Request`                                                            |
| Any method except GET | `405 Method Not Allowed`                                                    |
| ClassicBooks fails     | `500 Internal Server Error`                                                  |

The book comes from `GET {CLASSIC_BOOKS_URL}/ClassicBooks/random`. The message is published to
`ORG_ctm_01m1j08sx96792d2tysabvyadp__COLON__SuppliedSuggestionsTopic`, where `__COLON__` stands in for `:`. The same
topic is read by the Don't Forget demos.

## Project layout

```
bookoverflow/         the application: the HTTP handler, the ClassicBooks client, the Kafka producer
cmd/bookoverflow/     starts the service, from environment settings
bookoverflow/schema/  the Avro schema, embedded in the binary
internal/registry/    Avro encoding and decoding in the Confluent wire format
test/
    main_test.go          TestMain: starts the Collector, then the Kafka stack
    bookoverflow_test.go  service tests: a suggestion is published, and a request without an email is refused
    support_test.go       the ClassicBooks stub, the sample book
    kafka_support_test.go creates topics, and reads the published message back
```

## Git history

1. `Add failing tests for BookOverflow (franz-go, httpmock)`: the tests, before any application code.
2. `Add the BookOverflow application (franz-go, httpmock); the tests pass`: the application, with no Deployagram code.
3. The Deployagram commit: the ClassicBooks stub is wrapped by the `httpmock` recorder, the producer has
   `kafka-franzgo`'s hook, and each test's end is marked.

## Run the application

```bash
KAFKA_BROKERS=localhost:9092 SCHEMA_REGISTRY_URL=http://localhost:8081 CLASSIC_BOOKS_URL=http://localhost:9050 \
  go run ./cmd/bookoverflow
```

## Build

```bash
GOWORK=off go build ./...
```

## Run the tests

The tests need Docker, the images `confluentinc/cp-kafka:7.6.1` and `confluentinc/cp-schema-registry:7.6.1`, and the
Deployagram Collector image. The licence files `.env` and `.deployagram` are kept out of git. Copy them from the
Node BookOverflow demo, which is the same application and user. Licences expire, so check the date first.

```bash
set -a; source .env; set +a
go test ./... -v
```

## Deployagram instrumentation

* `TestMain` calls `gotest.MainWith`, starts the Kafka stack after the Collector, and configures the Collector with
  `kafka-stack`. No Proxy is started: ClassicBooks is an in-process stub.
* `httpmock.NewRecorder` wraps the ClassicBooks stub. It posts the request and the response to the Collector, in the
  Proxy's log format, because a stubbed call never reaches the Proxy.
* The producer has `kafka-franzgo`'s hook, which reports each produced message once the broker acknowledges it.
* `gotest.Setup` marks each test's end as `BookOverflowTest.<test name>`.
* `httpmock` leaves calls that match no stub on the real network, so the Collector stays reachable during a test.

## Known limits

* The `deployagram-go` packages are pinned to their published versions, so this repository can be checked out alone.

## License Files

You will need to obtain a license to be able to use Deployagram. This can be done through the deployagram.com site.
