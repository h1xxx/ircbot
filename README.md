# ircbot

An irc bot that fetches titles and descriptions from URLs.


## Build

Prerequisites: working go compiler.

```
$ git clone https://codeberg.org/h1x1337/ircbot.git
$ cd ircbot
$ make all
```


## Install

Manual install:

```
# make install
# systemctl daemon-reload
# systemctl enable ircbot
```

Install with a deb package:

```
$ ./scripts/create-deb-pkg
# dpkg -i build/ircbot_0.01-1_amd64.deb
```

Install with apt:

```
$ ./scripts/create-deb-pkg
# mkdir -p /opt/pkg
# cp build/ircbot_0.01-1_amd64.deb /opt/pkg
# cat <<EOF | tee /etc/apt/sources.list.d/local-pkg.sources
Types: deb
URIs: file:///opt/pkg
Suites: ./
Trusted: yes
EOF
# cd /opt/pkg
# apt install dpkg-dev
# dpkg-scanpackages . /dev/null | gzip > Packages.gz
# apt update
# apt install ircbot
```


## Configuration

The bot reads `/etc/ircbot.conf`. It is private, so it is neither packaged nor
installed. Create it from [the example](init/ircbot.conf.example), readable only
by root and the bot:

```
# install -m 640 -o root -g ircbot init/ircbot.conf.example /etc/ircbot.conf
```

The example is also installed to `/usr/share/doc/ircbot` by the deb package, and
to `/usr/local/share/doc/ircbot` by make.

Edit the file, then restart the service:

```
# systemctl restart ircbot
```

To log in to a registered account, set `auth`, `account` and `password`. Prefer
`sasl` over `nickserv` if the network supports it, and set `ssl_verify = true`.


## Usage

Just start the service or execute the binary in build dir.

The bot replies to URLs with their title and description.

Say `s/old/new/` to correct your latest message containing `old`:

```
<alice> i like tee
<alice> s/tee/tea/
<hal> alice meant: i like tea
```

`old` is a [regular expression](https://pkg.go.dev/regexp/syntax). Add `g` after
the last slash to replace all matches, `i` to ignore case. Write `/` as `\/`.


## Uninstall

Manual uninstall:

```
# systemctl stop ircbot
# systemctl disable ircbot
# make DESTDIR= PREFIX=/usr/local uninstall
```

Uninstall a deb package:

```
# dpkg -r ircbot
```

Uninstall with apt:

```
# apt remove ircbot
```


## Dependencies

*   [goirc](https://github.com/fluffle/goirc) - IRC library.
*   [goquery](https://github.com/PuerkitoBio/goquery) - to get info from HTML.


## License

AGPL 3.0 License
