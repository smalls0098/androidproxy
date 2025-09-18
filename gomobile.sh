rm -rf dist
mkdir dist
gomobile bind -v --target=android -androidapi 21 -o dist/proxy.aar -ldflags="-s -w" .