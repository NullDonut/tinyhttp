---
Title: Why I rewrote my Jai CLI tool in Rust
Published: true
Date: 2026-12-18
Summary: Add YAML metadata to the document
Tags:
    - rust
    - jai
---
# Why I rewrote my Jai CLI tool in Rust?

## Context
I made a really interesting CLI based task manager with a twist in Jai.It is known as [tm - Task Manager](https://github.com/nulldonut/tm).
It was a really future intended project with support of tags, YAML parsing, statuses and templates for (issues,discussions,etc.)

But RN why I am rewriting it in rust when Jai is really good language just like why am I larping but I have reasons which I gonna tell to explain my [larping](https://en.wikipedia.org/wiki/Larping_(slang)).

## The Switch
I started rewriting it in rust almost 6 days before from this published blog.The rust rewrite is completely different approach then the original jai code.Here are few of the reasons of me switching.

### Jai - lack of documentation
Jai, despite being a really good language and being in development for almost 10 years has almost no good documentation and as I use more obscure libraries for my usecase, documentation becomes neglibible, only documentation for me was compiler. Like Wow.

Now comparing it to Rust, there is almost documentation for everything and like very good documentation with examples and six ways to one thing.Almost any documentation I can just generate with a single command and it it really good.Moreover community support is really good.

### Jai - Community 
I will be genuinely honest with what I feel like Jai community is really bad or maybe came across none of good ones.Jai do has a small community on reddit but like more I stay on that more it becomes toxic. I will give you example:- 
There was a guy who asked when will Jai be opensourced or in open beta? 
A pretty normal question right? But one guy in comments said the following:- 

" Jon said in a stream that he will open source the compiler and he expects the mentally ill open source "community" or whatever you want to call these deranged individuals will ruin it"

So yeah , my another reason for switching.

### Jai - Performance
It is pretty known Rust is really fast.Despite Jai being still in development, it is really fast, almost comparable or even faster than go. But rust on another hand is on like a different level according to my usage.
Like here some figures if you want to know:

The following are commands of my task manager.

| Command | Jai | Rust |
| :-- | :--: | --: |
| Init | Same | Same |
| Help | Same | *Same |
| Add  | 52ms | 23ms |
| List | 74ms | 20ms |
| Search | 60ms | 20ms |

'*'-> Rust CLI is much better with industry standard CLI parsing via clap.
Add,List,Search command were performed via hyperfine with 1,00,000 parallel tasks.

## Conclusion 
My rewrite is completely original* and riyal* (*Terms and conditions apply)
You can go try it out at its unfinished state at [rtm](https://github.com/nulldonut/rtm)

PS :- RTM just means "rust task manager" hehe :)
