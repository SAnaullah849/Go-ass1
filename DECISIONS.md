# Decisions

1. The library keeps books in `map[string]library.Book` in `library/library.go`, while the bank keeps operations in `[]bank.Transaction` in `bank/bank.go`. The map gives the library direct lookup by its book ID, and a slice preserves successful bank operations in the order they happened. Swapping them would make library ID searches slower and less direct, while an ID map would not naturally represent ordered transaction history.

2. `(*Library).BorrowBook` in `library/library.go` must use a pointer receiver because it changes `IsBorrowed` for a stored book and writes the updated value back into the map. A value receiver would modify only a copy of the `Library` and would not persist the borrow state when callers use the normal library pointer. I checked this by borrowing a book through `librarySystem.BorrowBook`, then listing its state and confirming that a second borrow is rejected.

3. `Company.ListEmployees` in `company/company.go` stores values that implement `company.Employee` in `map[uint64]Employee`. It calls `GetDetails()` for each interface value, so Go dispatches to `FullTimeEmployee.GetDetails` or `PartTimeEmployee.GetDetails` according to the concrete value. The company map does not need a type switch for this because the interface method provides the correct behavior.

4. To list available library books in insertion order, I would add an `[]string` field to `Library` containing book IDs in the order they are added. `AddBook` would append the ID after a successful insertion, and `ListAvailableBooks` would walk that slice and look up each ID in `Books`. I would keep the map for fast ID lookup and add the slice specifically to preserve insertion order.

5. I performed a self-check because no reviewer is currently assigned. I checked the top menu and package builds, the duplicate and missing library cases, the 3-4-5 triangle, and the bank's invalid deposit and excessive withdrawal rules. The history includes only successful operations, and no code change was necessary after these checks.
