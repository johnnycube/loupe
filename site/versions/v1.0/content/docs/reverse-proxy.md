---
title: Reverse proxy and password
description: Put Caddy or nginx with a password and HTTPS in front of loupe, set LOUPE_ALLOWED_HOSTS, and avoid the errors host not allowed and 504.
weight: 110
---

loupe has no login, and access to its port is [worth as much as a shell](/docs/security) as loupe's user. Beyond localhost it
needs something in front that asks who is there. Two settings are required: the proxy asks for the password, and
`LOUPE_ALLOWED_HOSTS` tells loupe the name it is opened under. If only you use it, a VPN or an SSH tunnel is less work.

## The short way: an SSH tunnel

```sh
ssh -N -L 8787:localhost:8787 you@server.example.org
```

Then open `http://localhost:8787` on your own machine. Nothing has to be configured in loupe.

## Tell loupe its name

```yaml
environment:
  LOUPE_ALLOWED_HOSTS: loupe.example.org
```

loupe answers only to `localhost`, to IP addresses and to the names listed here. This protects you from web pages that point
a name of their own at your loupe (DNS rebinding). Separate several names with commas and leave the port out.

loupe has to be at the root of a host name. It cannot run below a path such as `example.org/loupe/`.

## Caddy

Both examples expect loupe in the same Docker network under the name `loupe`. If the proxy runs on the host, use
`127.0.0.1:8787` instead.

```text {filename="Caddyfile"}
loupe.example.org {
	header Content-Security-Policy "frame-ancestors 'none'"
	basic_auth {
		you $2a$14$REPLACE_WITH_THE_OUTPUT_OF_CADDY_HASH_PASSWORD
	}
	reverse_proxy loupe:8787
}
```

`caddy hash-password` asks for a password and prints the value that goes behind the name. Caddy gets the certificate by itself.

## nginx

```nginx
server {
    listen 443 ssl;
    server_name loupe.example.org;
    ssl_certificate     /etc/nginx/loupe.crt;
    ssl_certificate_key /etc/nginx/loupe.key;

    auth_basic           "loupe";
    auth_basic_user_file /etc/nginx/loupe.htpasswd;

    add_header Content-Security-Policy "frame-ancestors 'none'" always;

    location / {
        proxy_pass         http://loupe:8787;
        proxy_set_header   Host $host;
        proxy_read_timeout 15m;
    }
}
```

```sh
printf 'you:%s\n' "$(openssl passwd -apr1)" > loupe.htpasswd
```

`proxy_read_timeout` matters for **Rescan** and for the button that polls all sources. Both answer only when they are done,
and nginx gives up after 60 seconds by default. The scan itself goes on after a 504; only the message is lost.

## No frames

Both examples send `Content-Security-Policy: frame-ancestors 'none'`. With it, browsers refuse to show your loupe inside
another page, where you could click on something you do not see. If your dashboard shows loupe in a frame, put the address of
the dashboard in place of `'none'`.

## Single sign-on

Any proxy that checks the login before it passes the request on works, such as oauth2-proxy or Authelia. loupe does not read
user headers: everyone who gets through shares one queue and sees the same things.

## Pictures over HTTPS

When loupe is opened over HTTPS, browsers do not load pictures over plain HTTP into the page. A gallery whose files are only
available with `http://` addresses then shows empty cards. Open such a source through the tunnel.
