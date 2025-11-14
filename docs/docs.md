## Adding a New Example to dfc-tui
dfc-tui includes pre-defined Dockerfile examples that users can load from the menu. To add a new example, follow these steps:

1. Add the Dockerfile content
* Open internal/examples.go.
* Add a new entry to the examples map. The key will be the menu label, and the value is the Dockerfile content.

Example:

```go
"Ruby": `FROM ruby:3.3
WORKDIR /app
COPY Gemfile* ./
RUN bundle install
COPY . .
CMD ["ruby", "app.rb"]`,
```

> Tip: Use proper indentation and backticks (`) for multi-line strings.

2. Add the menu item
* Open internal/init.go.
* Add the new item to the items slice in InitialModel():

```go
items := []string{
    "📁 Try Your Own File",
    "🐍 Python Example",
    "🐹 Go Example",
    "📦 Node.js Example",
    "🦀 Rust Example",
    "☕ Java Example",
    "🅰️ Angular Example",
    "💎 Ruby Example",
}
```

> Tip: Choose an emoji that represents your language or framework.

3. Update menu selection logic

* Open internal/update.go.
* Inside the updateMenu function, add a new case for your menu cursor index:

```go
switch m.menuCursor {
case 1:
    example = examples["Python"]
case 2:
    example = examples["Go"]
case 3:
    example = examples["Node.js"]
case 4:
    example = examples["Rust"]
case 5:
    example = examples["Java"]
case 6:
    example = examples["Angular"]
case 7:
    example = examples["Ruby"] // <- new example
}
```
> Run `dfc-tui`
