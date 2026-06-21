# localerr

`localerr` is the application's error translation layer.

Its purpose is to separate:

* Business logic
* Infrastructure concerns (Postgres, Redis, etc.)
* HTTP concerns

The application should not know about HTTP status codes.

The endpoint layer should not know about Postgres error codes.

`localerr` translates between them.

---

# Philosophy

Most code should simply return:

```go
return err
```

Infrastructure errors are automatically translated into meaningful API errors.

Business logic can explicitly return errors when it knows the correct meaning:

```go
return localerr.NotFound("attribute not found")
```

Unknown errors become:

```json
{
    "error": "something went wrong"
}
```

This minimizes boilerplate while still producing useful API responses.

---

# Architecture

```text
app
    ↓
localerr
    ↓
localendpoint
```

### app

Produces:

```go
return err
```

or

```go
return localerr.NotFound("attribute not found")
```

### localerr

Converts:

```go
pgx.ErrNoRows
```

into:

```go
localerr.NotFound(...)
```

Converts:

```go
Postgres unique violation
```

into:

```go
localerr.Conflict(...)
```

Converts:

```go
unknown error
```

into:

```go
localerr.Internal(...)
```

### localendpoint

Writes HTTP responses using the normalized error.

`localendpoint` does not know about:

* Postgres
* Redis
* Domain errors
* Business logic

It only renders the result.

---

# Package Structure

```text
localerr/
    README.md

    registry.go      // mutable
    helpers.go       // mutable

    definition.go    // stable
    error.go         // stable
    kind.go          // stable
```

---

# Mutable Files

These are the files that should be modified when extending the system.

## registry.go

Contains:

* Error registration
* Error normalization
* Infrastructure error mappings

Examples:

```go
case IsNoRows(err):
    return NotFound("resource not found")

case IsUniqueViolation(err):
    return Conflict("duplicate resource")
```

This file answers:

> What does this error mean?

### Typical Changes

Add:

* Postgres mappings
* Redis mappings
* Domain mappings
* New infrastructure detection

---

## helpers.go

Contains public constructors.

Examples:

```go
func NotFound(message string) Error
func Conflict(message string) Error
func BadRequest(message string) Error
```

This file answers:

> How should developers create errors?

### Typical Changes

Add:

```go
func Unauthorized(message string) Error
```

when adding a new error kind.

---

# Stable Files

These files define the framework.

Most developers should not need to edit them.

---

## definition.go

Defines:

```go
type Definition struct
```

and supporting metadata.

---

## error.go

Defines:

```go
type Error struct
```

and generic helpers:

```go
New(...)
Wrap(...)
Is(...)
```

---

## kind.go

Defines:

```go
type Kind string
```

and the error kind registry.

Examples:

```go
KindBadRequest
KindNotFound
KindConflict
KindInternal
```

It also contains:

* HTTP status mappings
* Default messages

This file changes only when introducing a new error kind.

---

# Typical Usage

## Infrastructure Errors

Most code should simply return:

```go
if err != nil {
    return err
}
```

The framework will normalize it automatically.

Example:

```go
attribute, err := repo.GetAttribute(ctx, id)
if err != nil {
    return err
}
```

---

## Business Errors

When business logic knows the correct meaning:

```go
return localerr.NotFound("attribute not found")
```

```go
return localerr.BadRequest("attribute name is required")
```

```go
return localerr.Conflict("attribute name already exists")
```

---

## Detailed Business Errors

When additional context improves the API response:

```go
if localerr.IsUniqueViolation(err) {
    return localerr.Conflict(
        fmt.Sprintf(
            "name %q has already been used",
            attribute.Name,
        ),
    )
}
```

Result:

```json
{
    "error": "name \"rank\" has already been used"
}
```

---

# Error Resolution Order

Errors are resolved in this order:

### 1. Explicit Business Error

```go
return localerr.NotFound("attribute not found")
```

Used exactly as provided.

### 2. Infrastructure Normalization

```go
return err
```

Examples:

```go
pgx.ErrNoRows
```

↓

```go
localerr.NotFound(...)
```

```go
unique violation
```

↓

```go
localerr.Conflict(...)
```

### 3. Fallback

Unknown errors become:

```go
localerr.Internal(...)
```

which produces:

```json
{
    "error": "something went wrong"
}
```

---

# Adding a New Error Kind

Example:

```go
Unauthorized
```

## Step 1

Edit:

```text
kind.go
```

Add:

```go
KindUnauthorized
```

Add:

* HTTP status
* Default message

## Step 2

Edit:

```text
helpers.go
```

Add:

```go
func Unauthorized(message string) Error
```

Done.

No changes are required in:

```text
localendpoint
```

---

# Adding New Infrastructure Detection

Example:

```go
Redis timeout
```

Edit:

```text
registry.go
```

Add:

```go
case IsRedisTimeout(err):
    return Internal(err)
```

Done.

---

# Design Goal

The developer should not have to remember:

* HTTP status codes
* Postgres error codes
* Redis error codes

Most code should be:

```go
return err
```

or:

```go
return localerr.NotFound("attribute not found")
```

Everything else should be handled automatically by the framework.
