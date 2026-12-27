# wget -O /tmp/healthcheck  --post-data='{"name":"test"}' http://127.0.0.1:8000/healthcheck

wget -O /tmp/upload --header="Content-Type: application/epub+zip" --post-file='fractal-noise.epub' http://127.0.0.1:8000/upload
