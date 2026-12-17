# Practice Week 2 — Modeling a Catalog in Go

**Student:** Adilzhan Assylbek  
**Group:** SE-2504

## Project Description

The catalog uses a slice to store books in the order they were added. A map stores book IDs and their positions in the slice for fast searching. This approach avoids storing duplicate copies of books. The program also handles duplicate IDs and missing books using errors.

## Implemented Features

- Add books
- Find books by ID
- Rename books
- Search books by title
- Remove books
- Display all books
- Basic exercises B1–B4
- Intermediate exercises I1–I4
- Advanced exercises A1–A4

## Performance

Catalog uses a map and provides O(1) average lookup time. SliceCatalog uses a loop with O(n) lookup time, which is slower for large catalogs.

## How to Run

```bash
go run .
```