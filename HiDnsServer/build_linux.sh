export LDFLAGS='-s -w '

CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -ldflags="$LDFLAGS" -trimpath -o hidnslog_linux_amd64

rm -rf ../HiDnsLog
mkdir -p ../HiDnsLog

# cp -r ./console ../HiDnsLog
cp -r ./data ../HiDnsLog
cp -r ./templates ../HiDnsLog
cp -r ./html ../HiDnsLog
cp -r ./sslcert ../HiDnsLog

cp ./config.json ../HiDnsLog
cp ./http.json ../HiDnsLog
cp ./hidnslog_linux_amd64 ../HiDnsLog

cd ..
tar -zcvf ./hidnslog_linux_amd64-v1.2.1.tar.gz HiDnsLog