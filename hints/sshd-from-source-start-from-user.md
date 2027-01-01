# Download

```sh
https://cdn.openbsd.org/pub/OpenBSD/OpenSSH/portable/openssh-10.7p2.tar.gz
tar xzf openssh-10.7p2.tar.gz
```

# Build

```sh
cd openssh-10.7p1/

brew install openssl-devel
find /opt | grep -i openssl

CPPFLAGS="-I/opt/homebrew/opt/openssl@3/include" LDFLAGS="-L/opt/homebrew/opt/openssl@3/lib" ./configure --prefix=$PWD/..

make
make install

cd ..
```

# Check

```sh
sbin/sshd -h
```

# Prepare

```
Port 9023
ListenAddress 127.0.0.1
HostKey ~/.ssh/ssh_host_ed25519_key
PidFile ~/.ssh/sshd.pid

PubkeyAuthentication yes
PasswordAuthentication no
KbdInteractiveAuthentication no
# UsePAM no

# AllowUsers your_username
AuthorizedKeysFile .ssh/authorized_keys

PermitRootLogin no
AllowTcpForwarding no
X11Forwarding no
```

```sh
ssh-keygen -t ed25519 -f ~/.ssh/ssh_host_ed25519_key
```

```sh
$PWD/sbin/sshd -D -d -f $PWD/config
```
