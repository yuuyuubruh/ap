# DECISIONS.md – complete in your own words

The assignment asks for 3–6 sentences per prompt. Replace each note below with an explanation that matches code you have personally tested.

1. **Map vs slice:** In `library/library.go`, books are stored in `map[string]Book` so an ID can find a book directly and duplicate IDs can be checked. In `bank/bank.go`, transactions are stored in a slice because history is an ordered sequence and new operations are appended. Explain what lookup or ordering would become less convenient if you swapped these structures.

2. **Pointer receiver:** `Deposit` and `Withdraw` on `*BankAccount` change the account's balance and transaction slice. Explain what would happen if these methods used a value receiver, and describe the test you ran to verify the balance and history change.

3. **Interface dispatch:** `Company.employees` stores values of the `Employee` interface. `ListEmployees` calls `GetDetails()` on each value; Go dispatches the call to the concrete employee type's method. Explain how the two implementations format their details.

4. **Change request:** `ListAvailableBooks` currently ranges over a map, whose iteration order is not guaranteed. To preserve insertion order, describe adding an ordered ID slice to `Library`, appending each new ID in `AddBook`, and using that slice when listing available books.

5. **Checkpoint:** Write what your classmate/reviewer found and what you changed. If you missed the checkpoint, state that you performed the self-check and record its actual results. Do not invent a review.
