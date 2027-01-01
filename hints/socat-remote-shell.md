# Server

```sh
socat TCP4-LISTEN:9090,bind=127.0.0.1,reuseaddr,fork EXEC:'/bin/bash',pty,setsid,ctty,stderr,sigint,sane
```

# Tunnel

```sh
ssh -L 9090:127.0.0.1:9090 host
```

# Client

```sh
socat -,raw,echo=0 TCP4:127.0.0.1:9090
```
