Redis and the service can be deployed with running `docker-compose up`.

# Generate messages

To generate messages compile the generator with:
```
go build ./cmd/generator
```

Usage: generator [count of messages to generate]

The generator will connect to the default Redis port (6379) on localhost.
Then every 100 milliseconds it will create a random message to a random phone number.
By default ten messages are generated.
If you would like to stop the generator simply send a SIGTERM/SIGINT signal or hit Ctrl+C.

# Service

The message processing status can be checked with a GET request to `/toggle`.

It can be changed by sending a POST request to `/toggle`.

A GET request to the `/listSent` endpoint will return the list of sent messages.

# webhook.site

As the webhook.site has a limitof max 100 requests, here is a howto how to create a new one:
The webhook response is:

```
{
  "status": "Accepted",
  "messageId": "$request.uuid$"
}
```

The status code should be changed to 202 also, as per the requirements.

The webhook.site URL needs to be changed in the Dockerfile's `INSIDER_SENDER_WEBHOOK` environment variable.
