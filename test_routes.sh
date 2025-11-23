#!/bin/sh

echo 'curl --request GET http://localhost:8080/hello'
curl -X POST -H "Content-Type: application/json" -d '{"key1":"value1","key2":"value2"}' http://localhost:8080/hello
echo '---'
echo 'curl --request GET http://localhost:8080/snippet/view'
curl -X POST -H "Content-Type: application/json" -d '{"key1":"value1","key2":"value2"}' http://localhost:8080/snippet/view
echo '---'

echo 'curl --request GET http://localhost:8080/'
curl --request GET http://localhost:8080/
echo '---'

echo 'curl --request POST --header 'Content-Type: application/json' --data '{"title":"My Snippet","content":"This is the snippet content!."}' http://localhost:8080/snippet/create'
curl --request POST --header 'Content-Type: application/json' --data '{"title":"My Snippet","content":"This is the snippet content!."}' http://localhost:8080/snippet/create
echo '---'