# tinyhttp

A simple, but powerful GO framework (can call it) that parses templates, has custom 404 pages,handle blogs all without traditional HTML,CSS and JS.

## URL 
https://nulldonut.qzz.io

## Working
So basically how does it work:

- You create a blog as like a md file following CoreMark standards with YAML frontmatter. (Refer one of the post from the repo).
- My go program parses it on run time. (i.e.  you don't need to restart server for file matter to be parsed and appear).
- Heading is extracted via YAML frontmatter if not present slug is used. An inactive H1 AST tree parser is also present that will be implemented later on.(Code is there but commented).
- Date , summary and author are parsed.
- Create a pageData with sorted posted details by Date.
- This pageDate is then parsed again to HTML and rendered to create a valid HTML document.
- A template is attached with it and template is filled with info , styled and then parsed.

All this happens at runtime, with no pre parsing and stuff.

## What's special.
- XSS vuln. protection as well protection against injection attacks.
- Each post has yaml frontmatter declaring its status.
```
TITLE: your title
TAGS: tag1 tag2
PUBLISHED: false/true
SUMMARY: sum 
AUTHOR: author
DATE: date
``` 
- custom 404 page (not a big deal)
- Handle various server side error code (500,202 etc.)
- Markdown checking to ensure incorrect format issues.
- No JS used.
- Timeouts to handle false connection.

## Local Installation 
- Clone the repo
```
git clone https://github.com/nulldonut/tinyhttp
cd tinyhttp
```
- Build and run server executable
```
go build . &&
./tinyhttp
```

## Planned
- Reflect Tags and Summary in frontend.
- Loading pages 
- RSS feed and Tag pages
