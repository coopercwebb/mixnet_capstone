# e2e Data Flow Raw Logs

Raw logs from e2e proof section.

client1:

```
>>> resetkeys
Generating NEW keys...
New Identity Created! Public Key: RTheuKs6WhbIpd3Hoe/EabNRSu08zHTPHiAMUaUSqVw=
NOTE: You must re-subscribe/register with the network.
>>> addfriend bob L4zg9pCQKN8xJLw4LC2P066TKqxggrR0f7P+TYPQaHU=
Added friend 'bob'
>>> sendmessage bob test
 >> Sending Loopix Packet (281 bytes) via mixnode1:8080...
Error sending packet: server returned status: 401 Unauthorized
>>> subscribe
Contacting Auth Service (Payment)...
Payment Successful. Authenticating...
>>> Logged In Successfully! Token sequence: eyJhbGciOiJIUzI...
>>> sendmessage bob test
 >> Sending Loopix Packet (281 bytes) via mixnode1:8080...
 >> Message Sent Successfully!
```

client2:

```
>>> resetkeys
Generating NEW keys...
New Identity Created! Public Key: L4zg9pCQKN8xJLw4LC2P066TKqxggrR0f7P+TYPQaHU=
NOTE: You must re-subscribe/register with the network.
>>> pubkey
My Public Key: L4zg9pCQKN8xJLw4LC2P066TKqxggrR0f7P+TYPQaHU=
>>> subscribe
Contacting Auth Service (Payment)...
Payment Successful. Authenticating...
>>> Logged In Successfully! Token sequence: eyJhbGciOiJIUzI...
>>>
[INBOX] You received 1 new message(s)!
  Msg 1: test
```


auth:

```
2025/12/05 00:07:36 Processing payment/renewal for RTheuKs6Wh

[GIN] 2025/12/05 - 00:07:36 | 200 |   16.284375ms |      172.18.0.8 | POST     "/subscribe"

[GIN] 2025/12/05 - 00:07:36 | 200 |   14.328083ms |      172.18.0.8 | POST     "/auth/init"

[AUTH] Verified & Minted Token for RTheuKs6Wh...

[GIN] 2025/12/05 - 00:07:36 | 200 |    2.156792ms |      172.18.0.8 | POST     "/auth/verify"

[GIN] 2025/12/05 - 00:07:42 | 403 |    3.451625ms |     172.18.0.10 | POST     "/auth/init"

[GIN] 2025/12/05 - 00:07:52 | 403 |     4.68925ms |     172.18.0.10 | POST     "/auth/init"

[GIN] 2025/12/05 - 00:08:02 | 403 |    3.774792ms |     172.18.0.10 | POST     "/auth/init"

[GIN] 2025/12/05 - 00:08:12 | 403 |   14.279333ms |     172.18.0.10 | POST     "/auth/init"

[GIN] 2025/12/05 - 00:08:22 | 403 |    6.382833ms |     172.18.0.10 | POST     "/auth/init"

2025/12/05 00:08:24 Processing payment/renewal for L4zg9pCQKN

[GIN] 2025/12/05 - 00:08:24 | 200 |   12.267792ms |     172.18.0.10 | POST     "/subscribe"

[GIN] 2025/12/05 - 00:08:24 | 200 |   11.086291ms |     172.18.0.10 | POST     "/auth/init"

[AUTH] Verified & Minted Token for L4zg9pCQKN...

[GIN] 2025/12/05 - 00:08:24 | 200 |    2.352583ms |     172.18.0.10 | POST     "/auth/verify"
```

mixnode1:

```
[MIX] Packet buffered. Pool size: 1

[GIN] 2025/12/05 - 00:07:39 | 200 |    1.291083ms |      172.18.0.8 | POST     "/packet"

[MIX] Flushing 1 packets...

Forwarded to http://mixnode2:8080/packet⁠ (Status: 200 OK)
```

mixnode2:

```
[MIX] Packet buffered. Pool size: 1

[GIN] 2025/12/05 - 00:07:41 | 200 |     653.416µs |     172.18.0.11 | POST     "/packet"

[MIX] Flushing 1 packets...

Forwarded to http://mixnode3:8080/packet⁠ (Status: 200 OK)
```

mixnode3:

```
[MIX] Packet buffered. Pool size: 1

[GIN] 2025/12/05 - 00:07:41 | 200 |     659.375µs |      172.18.0.9 | POST     "/packet"

[MIX] Flushing 1 packets...

Forwarded to http://provider:8081/message⁠ (Status: 200 OK)
```

provider:

```
[GIN] 2025/12/05 - 00:07:32 | 401 |      124.25µs |     172.18.0.10 | GET      "/messages"

[GIN] 2025/12/05 - 00:07:39 | 200 |     629.167µs |      172.18.0.8 | GET      "/messages"

[PROVIDER] Received message for L4zg9pCQKN...

[GIN] 2025/12/05 - 00:07:41 | 200 |     704.167µs |      172.18.0.7 | POST     "/message"

[GIN] 2025/12/05 - 00:07:42 | 401 |      69.958µs |     172.18.0.10 | GET      "/messages"

[GIN] 2025/12/05 - 00:07:49 | 200 |      229.25µs |      172.18.0.8 | GET      "/messages"

[GIN] 2025/12/05 - 00:07:52 | 401 |      95.125µs |     172.18.0.10 | GET      "/messages"

[GIN] 2025/12/05 - 00:07:59 | 200 |     171.167µs |      172.18.0.8 | GET      "/messages"

[GIN] 2025/12/05 - 00:08:02 | 401 |      99.583µs |     172.18.0.10 | GET      "/messages"

[GIN] 2025/12/05 - 00:08:09 | 200 |     127.834µs |      172.18.0.8 | GET      "/messages"

[GIN] 2025/12/05 - 00:08:12 | 401 |     399.041µs |     172.18.0.10 | GET      "/messages"

[GIN] 2025/12/05 - 00:08:19 | 200 |      822.25µs |      172.18.0.8 | GET      "/messages"

[GIN] 2025/12/05 - 00:08:22 | 401 |      152.75µs |     172.18.0.10 | GET      "/messages"

[GIN] 2025/12/05 - 00:08:29 | 200 |     159.209µs |      172.18.0.8 | GET      "/messages"

[PROVIDER] Delivered 1 messages to L4zg9pCQKN...

[GIN] 2025/12/05 - 00:08:32 | 200 |      399.25µs |     172.18.0.10 | GET      "/messages"
```
