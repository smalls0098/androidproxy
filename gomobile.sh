rm -rf dist
mkdir dist
gomobile bind -v --target=android/arm,android/arm64 -androidapi 21 -o dist/proxy.aar -ldflags="-s -w" .