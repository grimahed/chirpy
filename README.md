Welcome to the offbrand Twitter! (I will not refer to it as X, not sorry Elon)

DO NOT USE THIS AS AN OFFICIAL PRODUCT TO MARKET

This uses postgresql and the Go toolchain, responses and fields are in json.
You will need to make your own .env file with SECRET_KEY, DB_URL, POLKA_KEY, and PLATFORM="dev" if you actually want to be authorized for any deep dev work

<img width="791" height="296" alt="Screenshot 2026-12-31 072845" src="https://github.com/user-attachments/assets/315d54ad-bb38-4409-b32e-99d642411ac3" />

- reset resets the database
- chirps validates and posts a chirp
- users creates a user
- login will log a user in
- refresh refreshes the users token so they can stay logged in
- revoke revokes the refresh key
- PUT users updates the users email and password
- polka/webhook upgrades the user to figurative premium
- GET chirps takes an optional author_id field to provide just that users chirps and just responds with with everyones if left blank
  - This will also take an option sort field, asc for newest to oldest, desc for oldest to newest
- GET chirps/{chirpID} will respond with just that chirp
- DELETE chirps/{chirpID} will delete the chirp

Feel free to download this and perform your own additions or modifications!
You can install this with: go get github.com/grimahed/chirpy
