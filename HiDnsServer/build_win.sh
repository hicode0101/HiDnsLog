export LDFLAGS='-s -w '

CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -ldflags="$LDFLAGS" -trimpath -o hidnslog_windows_amd64.exe

rm -rf ../HiDnsLog
mkdir -p ../HiDnsLog

# cp -r ./console ../HiDnsLog
cp -r ./data ../HiDnsLog
cp -r ./templates ../HiDnsLog
cp -r ./html ../HiDnsLog
cp -r ./sslcert ../HiDnsLog

cp ./config.json ../HiDnsLog
cp ./http.json ../HiDnsLog
cp ./hidnslog_windows_amd64.exe ../HiDnsLog

cd ..
zip -r ./hidnslog_windows_amd64-v1.2.1.zip HiDnsLog