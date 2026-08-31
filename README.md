# web-lang-detector

> Tells you what language a web page is in and which country it comes from,
> from the page itself — no API, no key, no model.

![Go](https://img.shields.io/badge/Go-1.24%2B-00ADD8?logo=go&logoColor=white)
![Dependencies](https://img.shields.io/badge/dependencies-1-brightgreen)
![Licence](https://img.shields.io/badge/licence-MIT-blue)

One binary, one dependency (`golang.org/x/net/html`), no service to call. It
fetches the page, reads what the page already declares about itself, and falls
back to weaker signals when the declarations are missing.

I wrote it alongside an AI, and wrote about what that was actually like:
[English](https://blog.jeremiegoldberg.com/en/blogs/coding-with-ai/)
· [Français](https://blog.jeremiegoldberg.com/blogs/coder-avec-ia/).

## Install

```sh
go install github.com/jeremiegoldberg/web-lang-detector@latest
```

Or from a clone:

```sh
go build -o web-lang-detector .
```

## Use

```console
$ web-lang-detector https://www.spiegel.de
url        https://www.spiegel.de
language   de
country    DE
confidence high
```

`-json` gives you something a pipeline can read:

```console
$ web-lang-detector -json https://www.spiegel.de | jq -r .country
DE
```

```
-json               print the result as JSON, for use in a pipeline
-timeout duration   how long to wait for the page (default 30s)
```

Exit codes: `0` on a result, `1` when the page could not be fetched or parsed,
`2` on bad arguments.

## How it decides

Signals, strongest first. The first one that answers wins.

**Language**

1. `Content-Language` HTTP header
2. `lang` attribute on `<html>`
3. `<meta http-equiv="content-language">` and `og:locale`
4. `hreflang` links
5. Keyword frequency in the text — the weak one, and the last resort

**Country**

1. `hreflang` with a region subtag
2. `og:locale` with a country code
3. The TLD — `.de` → DE, `.fr` → FR, and the rest of the obvious ones
4. Legal boilerplate: *Impressum*, *Mentions légales*, *Privacy Policy*
5. Phone number formats in the page

`confidence` is `high` when both language and country came out, `medium` when
one did, `low` otherwise. It describes how much of the answer is filled in, not
how likely it is to be right.

## Where it is wrong

- **A `.com` tells you nothing.** Most of the country signal comes from TLDs, so
  the entire generic-TLD internet lands on the fallbacks.
- **Multilingual sites return one answer.** It reports the page it was given,
  not the site, and a site that serves different languages by geography will
  answer differently depending on where you run it from.
- **Client-side rendering defeats it.** It reads the HTML that arrives. A page
  that decides its language in JavaScript looks empty.
- **The keyword fallback is crude.** Five languages, common-word counting. It is
  there so the tool answers something rather than nothing, and it is the reason
  `confidence` exists.
- **A CDN or a registrar is not a country.** Serving from Frankfurt says nothing
  about who publishes the page.

If you need this to be right rather than approximately right, you want a real
language identification model — `lingua`, `cld3` — and this is not that.

## Licence

MIT.
