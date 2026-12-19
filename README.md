# Assignment 1 – Go Basics

## Run
From this folder:

```bash
go run .
```

Run static checks:

```bash
gofmt -w .
go vet ./...
```

## Packages
- `library`: book map, duplicate checks, borrow/return operations.
- `shapes`: `Shape` interface and four implementations.
- `company`: `Employee` interface and employee map.
- `bank`: account methods and transaction history.

## Sample sessions

### Shapes
Choose `2`; expected values include:
- Rectangle: area 12.00, perimeter 14.00
- Circle: area 3.14, perimeter 6.28
- Square: area 4.00, perimeter 8.00
- Triangle: area 6.00, perimeter 12.00

### Library
Choose `1`, then add a book with ID `B1`. Add `B1` again to see the duplicate-ID error. Choose `4` to list available books.

### Company
Choose `3`, add a full-time employee and a part-time employee, then choose list employees. The map iteration order is not guaranteed.

### Bank
Choose `4`, deposit `100`, withdraw `30`, view balance and transaction history. Try depositing `0` and withdrawing more than the balance to see validation errors.

## Before submission
Update the module path in `go.mod` and imports if your GitHub username differs from `student`. Add your own `DECISIONS.md` answers and genuine Git commits on at least two different days. Zip the folder including `.git`.
