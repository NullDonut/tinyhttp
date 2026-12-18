---
Title: This site is not HTML
Published: true
Summary: Add YAML metadata to the document
Date: 2026-12-02
Tags:
    - markdown
    - goldmark
---
# This site is not HTML
 
Yeahh the following you are reading is not HTML* (Yeah it parsed to HTML but from MD).This might sound dumb and you might say why bother doing all this shit.But as my legendary inspiration [mister Zozin](https://twitch.tv/tsoding) said, do it the harder way.But yeah so basically this is how this site works.

## Working

```
Raw MD Files
         |
         V
Fetch Title,Date and Slugs (Via AST and goldmark meta)
         |
         V
Parse the MD files using Goldmark
         |
         V
Put the all the parsed into Template
         |
         V
Boo yeah, it is done
```

I abstracted a lot of parts for a normal guy to understand a basic functioning.

There are multiple checks for **non headed (files with no heading) files , XSS vuln. protection** and some extra stuff.This is the basic idea of this particular parsing.

## Why I chose GO

There are muliple reasons of me using GO for this project not like ultra high level languages (like JS) and low level languages (like C).

### JS
Tbh frank, I hate JS.
Like its semantics and behaviour is uttery absurd in myopinion.I can handle error handling in Go but not this behaviour of JS.

### C
I like C, but then this project would have taken a gazzilion years to make.
Cause there is no definite to handle HTTP in C.I gotta make my own.
Moreover many things like dynamic arrays ,AST parsing, goldmark, Mux, Server error handling etc.I had to make myself that's why.

## Conclusion
IDL ,how to coclude it is my first blog so idk.But yeah this is the site and here is sorcecode. [tinyhttp](https://github.com/nulldonut/tinyhttp) . Go use it try it out ,clone it out. Make your own md blogs , add your own Templates.

:)

PS:Crossroads is hella peak
