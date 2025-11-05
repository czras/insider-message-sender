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

A Redis deployment is available with running `docker-compose up`.
