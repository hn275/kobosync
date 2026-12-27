# wget -O /tmp/healthcheck  --post-data='{"name":"test"}' http://127.0.0.1:8000/healthcheck

# wget -O /tmp/upload1 --header="Content-Type: application/epub+zip" --post-file='./artifacts/geese-with-opinions.epub' http://127.0.0.1:8000/upload
# wget -O /tmp/upload2 --header="Content-Type: application/epub+zip" --post-file='./artifacts/my-sock-ran-for-mayor.epub' http://127.0.0.1:8000/upload
# wget -O /tmp/upload3 --header="Content-Type: application/epub+zip" --post-file='./artifacts/the-reluctant-toaster.epub' http://127.0.0.1:8000/upload
# wget -O /tmp/upload4 --header="Content-Type: application/epub+zip" --post-file='./artifacts/quantum-pancakes-for-beginners.epub' http://127.0.0.1:8000/upload
# wget -O /tmp/upload5 --header="Content-Type: application/epub+zip" --post-file='./artifacts/a-field-guide-to-invisible-cheese.epub' http://127.0.0.1:8000/upload
#
wget -O /tmp/download --header="Accept: application/text" http://127.0.0.1:8000/books?lastID=urn:uuid:85232da7-3dea-4995-9ab6-46491ec6a47a&limit=1
