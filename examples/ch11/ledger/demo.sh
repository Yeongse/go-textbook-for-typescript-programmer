#!/bin/sh
# サーバーを起動し、順にリクエストを送る
./ledgerd -store sql 2> server.log &
sleep 0.5

post() { # post パス キー 本文
  curl -s -w '→ %{http_code}\n' -X POST "localhost:18081$1" -H "Idempotency-Key: $2" -d "$3"
}
get() {
  curl -s -w '→ %{http_code}\n' "localhost:18081$1"
}

echo "① 口座を2つ作る"
post /accounts "" '{"id":"alice"}'
post /accounts "" '{"id":"bob"}'

echo "② aliceに1000を入金する"
post /deposits dep-1 '{"account":"alice","amount":1000}'

echo "③ aliceからbobへ300を送る"
post /transfers tr-1 '{"from":"alice","to":"bob","amount":300}'

echo "④ 同じキーで、もう一度送る"
post /transfers tr-1 '{"from":"alice","to":"bob","amount":300}'

echo "⑤ 残高より多く送ろうとする"
post /transfers tr-2 '{"from":"alice","to":"bob","amount":5000}'

echo "⑥ 残高と記録を見る"
get /accounts/alice
get /accounts/bob
get /accounts/alice/entries

kill -TERM $!
wait
