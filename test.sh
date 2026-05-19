#!/bin/bash
BASE="http://localhost:8080"

echo "=== Create note 1 ==="
curl -s -X POST $BASE/notes -H "Content-Type: application/json" -d '{"content":"first"}' | jq .

echo "=== Create note 2 ==="
curl -s -X POST $BASE/notes -H "Content-Type: application/json" -d '{"content":"second"}' | jq .

echo "=== GetAll ==="
curl -s -X GET $BASE/notes | jq .

echo "=== GetById 1 ==="
curl -s -X GET $BASE/notes/11 | jq .

echo "=== Update 1 ==="
curl -s -X PUT $BASE/notes/11 -H "Content-Type: application/json" -d '{"content":"updated"}' | jq .

echo "=== Delete 2 ==="
curl -s -X DELETE $BASE/notes/12 | jq .

echo "=== GetAll after delete ==="
curl -s -X GET $BASE/notes | jq .

echo "=== DeleteAll ==="
curl -s -X DELETE $BASE/notes | jq .

echo "=== GetAll after deleteAll ==="
curl -s -X GET $BASE/notes | jq .