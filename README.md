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

Edit `/etc/ircbot.conf` and restart the service:

```
# systemctl restart ircbot
```

Installing creates the file from [init/ircbot.conf](init/ircbot.conf), unless it
already exists. Uninstalling with make leaves it in place.


## Usage

Just start the service or execute the binary in build dir.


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
