## `CH16-L1`
Go Proverbs

Similar to the Zen of Python that we covered in the "Learn Python" course, the Go Proverbs are a beautiful collection of wise words from Rob Pike, one of Go's creators.

> Don't communicate by sharing memory, share memory by communicating.

> Concurrency is not parallelism.

> Channels orchestrate; mutexes serialize.

> The bigger the interface, the weaker the abstraction.

> Make the zero value useful.

> interface{} says nothing.

> Gofmt's style is no one's favorite, yet gofmt is everyone's favorite.

> A little copying is better than a little dependency.

> Syscall must always be guarded with build tags.

> Cgo must always be guarded with build tags.

> Cgo is not Go.

> With the unsafe package there are no guarantees.

> Clear is better than clever.

> Reflection is never clear.

> Errors are values.

> Don't just check errors, handle them gracefully.

> Design the architecture, name the components, document the details.

> Documentation is for users.

> Don't panic.

Watch Gopherfest 2015 Go Proverbs with Rob Pike.

## `CH15-L4`

Iota

Go has a language feature, that when used with a type definition (and if you squint really hard), kinda looks like an enum (but it's not). It's called iota.

``` go
type sendingChannel int

const (
    Email sendingChannel = iota
    SMS
    Phone
)
```

The iota keyword is a special keyword in Go that creates a sequence of numbers. It starts at 0 and increments by 1 for each constant in the const block. So in the example above, Email is 0, SMS is 1, and Phone is 2.

Go developers sometimes use iota to create a sequence of constants to represent a set of related values, much like you would with an enum in other languages. But remember, it's not an enum. It's just a sequence of numbers.
Assignment

Define an `emailStatus` type that uses iota syntax to represent the following states:

  - `EmailBounced`: 0
  - `EmailInvalid`: 1
  - `EmailDelivered`: 2
  - `EmailOpened`: 3

## `CH15-L1`

Lack of Enums

My least favorite part of Go? Glad you asked. It's Go's lack of enums, sum types, tagged unions, etc. Compared to other statically typed languages like:

    Rust
    TypeScript
    OCaml

Go's type system just isn't as powerful. It's more similar to C's type system than it is to Rust's. It's more concerned with simplicity than it is with expressiveness.
Error Handling

In Rust, like Go, errors are just values. In Go, we write something like this:

``` go
user, err := getUser()
if err != nil {
    return fmt.Errorf("failed to get user: %w", err)
}
// do something with user

In Rust, we can do something like this:

let user_result = get_user();
let user = match user_result {
    Ok(user) => user,
    Err(error) => return Err(format!("failed to get user: {}", error)),
};
```

In Rust, the get_user function returns a Result type: a type that is either an Ok or an Err. The compiler forces the developer to handle the error case before they can continue with the happy path (using the user data).

In Go, the developer can choose to happily ignore the error value if they choose and use the user data, even if it's invalid (probably nil or an empty struct).

The support for enums in Rust makes it easier to write bug-free code.
Assignment

A lazy Go programmer wrote the handleEmailBounce function... just because the compiler doesn't force us to check errors doesn't mean we shouldn't!

Take a look at the updateStatus and track methods in the user.go file. Handle their errors properly, and use the fmt.Errorf function and the %w formatting verb to add useful context to the errors.

    If updateStatus fails, return an error saying "error updating user status: ERR"
    If track fails, return an error saying "error tracking user bounce: ERR"

Where ERR is the error returned by the method.

## `CH14-L7`

Parametric Constraints

Your interface definitions, which can later be used as constraints, can accept type parameters as well.

``` go
// The store interface represents a store that sells products.
// It takes a type parameter P that represents the type of products the store sells.
type store[P product] interface {
	Sell(P)
}

type product interface {
	Price() float64
	Name() string
}

type book struct {
	title  string
	author string
	price  float64
}

func (b book) Price() float64 {
	return b.price
}

func (b book) Name() string {
	return fmt.Sprintf("%s by %s", b.title, b.author)
}

type toy struct {
	name  string
	price float64
}

func (t toy) Price() float64 {
	return t.price
}

func (t toy) Name() string {
	return t.name
}

// The bookStore struct represents a store that sells books.
type bookStore struct {
	booksSold []book
}

// Sell adds a book to the bookStore's inventory.
func (bs *bookStore) Sell(b book) {
	bs.booksSold = append(bs.booksSold, b)
}

// The toyStore struct represents a store that sells toys.
type toyStore struct {
	toysSold []toy
}

// Sell adds a toy to the toyStore's inventory.
func (ts *toyStore) Sell(t toy) {
	ts.toysSold = append(ts.toysSold, t)
}

// sellProducts takes a store and a slice of products and sells
// each product one by one.
func sellProducts[P product](s store[P], products []P) {
	for _, p := range products {
		s.Sell(p)
	}
}

func main() {
	bs := bookStore{
		booksSold: []book{},
	}

    // By passing in "book" as a type parameter, we can use the sellProducts function to sell books in a bookStore
	sellProducts[book](&bs, []book{
		{
			title:  "The Hobbit",
			author: "J.R.R. Tolkien",
			price:  10.0,
		},
		{
			title:  "The Lord of the Rings",
			author: "J.R.R. Tolkien",
			price:  20.0,
		},
	})
	fmt.Println(bs.booksSold)

    // We can then do the same for toys
	ts := toyStore{
		toysSold: []toy{},
	}
	sellProducts[toy](&ts, []toy{
		{
			name:  "LEGO bricks",
			price: 10.0,
		},
		{
			name:  "Barbie",
			price: 20.0,
		},
	})
	fmt.Println(ts.toysSold)
}
```

Assignment

The chief architect at `Textio` has decided she wants to implement billing with generics. Specifically, she wants us to create a new `biller` interface. A `biller` is an interface that can be used to charge a customer, and it can also report its name.

There are two kinds of `billers:`

  - `userBiller` (cheaper)
  - `orgBiller` (more expensive)

A customer is either a user or an org. A user will be billed with a `userBiller` and an org with an `orgBiller.`

Create the new `biller` interface. It should have 2 methods:

- `Charge`
- `Name`

The good news is that the architect already wrote the userBiller and orgBiller types for us that fulfill this new biller interface. Use the definitions of those types and their methods to figure out how to write the biller interface definition.

## `CH14-L6`

Interface Type Lists

When generics were released, a new way of writing interfaces was also released at the same time!

Traditional interfaces in Go are method-based: a type satisfies an interface if it has the required methods.

With generics, we also got type-set (type-list) interfaces. Instead of listing methods, they list the concrete (or underlying) types that are allowed. These are mostly used as constraints on type parameters.

For example, to use < and > on a type parameter T, the compiler must know T is ordered. A type-list interface spells out exactly which types count as ordered:

``` go
// Ordered matches any type that supports <, <=, >, and >=.
type Ordered interface {
    ~int | ~int8 | ~int16 | ~int32 | ~int64 |
        ~uint | ~uint8 | ~uint16 | ~uint32 | ~uint64 | ~uintptr |
        ~float32 | ~float64 |
        ~string
}

// Because T is constrained by Ordered, the compiler knows
// that < is valid for any T used with this function.
func Min[T Ordered](a, b T) T {
    if a < b {
        return a
    }
    return b
}
```

## `CH14-L5`

Constraints

Sometimes you need your generic function to know something about the types it operates on. The example we used in the first exercise didn't need to know anything about the types in the slice, so we used the built-in any constraint:

``` go
func splitAnySlice[T any](s []T) ([]T, []T) {
    mid := len(s)/2
    return s[:mid], s[mid:]
}
```

Constraints are just interfaces that allow us to write generics that only operate within the constraints of a given interface type. In the example above, the any constraint is the same as the empty interface because it means the type in question can be anything.
Creating a Custom Constraint

Let's take a look at the example of a concat function. It takes a slice of values and concatenates the values into a string. This should work with any type that can represent itself as a string, even if it's not a string under the hood. For example, a user struct can have a `.String()` that returns a string with the user's name and age.

``` go
type stringer interface {
    String() string
}

func concat[T stringer](vals []T) string {
    result := ""
    for _, val := range vals {
        // this is where the .String() method
        // is used. That's why we need a more specific
        // constraint instead of the any constraint
        result += val.String()
    }
    return result
}
```

Assignment

We have different kinds of "line items" that we charge our customer's credit cards for. Line items can be things like "subscriptions" or "one-time payments" for email usage.

Complete the `chargeForLineItem` function.

- [ ] Check if the user has a balance with enough funds to be able to pay for the cost of the `newItem.`
- [ ] If they don't, then return an "insufficient funds" error and zero values for the other return values.
- [ ] If they do have enough funds:
    - [ ] Add the line item to the user's history by appending the `newItem` to the slice of `oldItems.` This new slice is your first return value.
    - [ ] Calculate the user's new balance by subtracting the cost of the new item from their balance. This is your second return value.


## `CH14-L1`

Generics in Go

As we've mentioned, Go does not support classes. For a long time, that meant that Go code couldn't easily be reused in many cases. For example, imagine some code that splits a slice into 2 equal parts. The code that splits the slice doesn't care about the types of values stored in the slice. Before generics, we needed to write the same code for each type, which is a very `un-DRY` thing to do.

``` go
func splitIntSlice(s []int) ([]int, []int) {
    mid := len(s)/2
    return s[:mid], s[mid:]
}

func splitStringSlice(s []string) ([]string, []string) {
    mid := len(s)/2
    return s[:mid], s[mid:]
}
```

In Go 1.18 however, support for generics was released, effectively solving this problem!
Type Parameters

Put simply, generics allow us to use variables to refer to specific types. This is an amazing feature because it allows us to write abstract functions that drastically reduce code duplication.

``` go
func splitAnySlice[T any](s []T) ([]T, []T) {
    mid := len(s)/2
    return s[:mid], s[mid:]
}
```

In the example above, T is the name of the type parameter for the `splitAnySlice` function, and we've said that it must match the any constraint, which means it can be anything. This makes sense because the body of the function doesn't care about the types of things stored in the slice.

``` go
firstInts, secondInts := splitAnySlice([]int{0, 1, 2, 3})
fmt.Println(firstInts, secondInts)
```

Assignment

At `Textio` we store all the emails for a campaign in memory as a slice. We store payments for a single user in the same way.

Complete the `getLast()` function. It should be a generic function that returns the last element from a slice, no matter the types stored in the slice. If the slice is empty, it should return the zero value of the type.
Tip: Zero Value of a Type

Creating a variable that's the zero value of a type is easy:

``` go
var myZeroInt int
```

It's the same with generics, we just have a variable that represents the type:

``` go
var myZero T
```


## `CH13-L5`

`RW` Mutex

The standard library also exposes a sync.RWMutex

In addition to these methods:

``` go
	Lock()
	Unlock()
```

The sync.RWMutex also has these methods for concurrent reads:

``` go
	RLock()
	RUnlock()
```

The `sync.RWMutex` improves performance in read-intensive processes. Multiple `goroutines` can safely read from the map simultaneously, as many `RLock()` calls can occur at the same time. However, only one `goroutine` can hold a Lock(), and during this time, all `RLock()` operations are blocked.

Assignment

Let's update our same code from the last assignment, but this time we can speed it up by allowing readers to read from the map concurrently.

Run the new test suite. You'll notice that it hangs forever and you'll need to cancel it.

Update the val method to only lock the mutex for reading.

## `CH13-L1`

Mutexes in Go

Mutexes allow us to lock access to data. This ensures that we can control which `goroutines` can access certain data at which time.

Go's standard library provides a built-in implementation of a mutex with the sync.Mutex type and its two methods:

``` go
	.Lock()
	.Unlock()
```

We can protect a block of code by surrounding it with a call to Lock and Unlock as shown on the protected() function below.

It's good practice to structure the protected code within a function so that defer can be used to ensure that we never forget to unlock the mutex.

``` go
func protected(){
    mu.Lock()
    defer mu.Unlock()
    // the rest of the function is protected
    // any other calls to `mu.Lock()` will block
}
```

Mutexes are powerful. Like most powerful things, they can also cause many bugs if used carelessly.

Maps Are Not Thread-Safe

Maps are not safe for concurrent use! If you have multiple `goroutines` accessing the same map, and at least one of them is writing to the map, you must lock your maps with a mutex.

Assignment

We send emails across many different `goroutines` at `Textio.` To keep track of how many we've sent to a given email address, we use an in-memory map.

Our `safeCounter` struct is unsafe! Update the inc() and val() methods so that they utilize the `safeCounter's` mutex to ensure that the map is not accessed by multiple `goroutines` at the same time.

Note: `Wasm` Is Single-Threaded

Now, it's worth pointing out that our execution engine on `Boot.dev` uses web assembly to run the code you write in your browser. Web assembly is single-threaded, which awkwardly means that maps are thread-safe in web assembly. I've simulated a multi-threaded environment with the `slowIncrement` and `slowVal` functions.

In reality, any Go code you write may or may not run on a single-core machine, so it's always best to write your code so that it is safe no matter which hardware it runs on.

## `CH12-L1`

What Is Concurrency?

Concurrency is the ability to perform multiple tasks at the same time. Typically, our code is executed one line at a time, one after the other. This is called sequential execution or synchronous execution.

If the computer we're running our code on has multiple cores, we can even execute multiple tasks at exactly the same time. If we're running on a single core, a single core executes code at almost the same time by switching between tasks very quickly. Either way, the code we write looks the same in Go and takes advantage of whatever resources are available.
How Does Concurrency Work in Go?

Go was designed to be concurrent, which is a trait fairly unique to Go. It excels at performing many tasks simultaneously safely using a simple syntax.

There isn't a popular programming language in existence where spawning concurrent execution is quite as elegant, at least in my opinion.

Concurrency is as simple as using the go keyword when calling a function:

``` go
go doSomething()
```

In the example above, `doSomething()` will be executed concurrently with the rest of the code in the function. The go keyword is used to spawn a new `goroutine`.
How Does Concurrency Work in Go?

At `Textio` we send a lot of network requests. Each email we send must go out over the internet. To serve our millions of customers, we need a single Go program to be capable of sending thousands of emails at once.

Edit the `sendEmail()` function to execute its anonymous function concurrently so that the "received" message prints after the "sent" message.
Assignment

## `CH11-L1`

Packages

Every Go program is made up of packages.

You have probably noticed the package main at the top of all the programs you have been writing.

A package named "main" has an `entrypoint` at the main() function. A main package is compiled into an executable program.

A package by any other name is a "library package". Libraries have no entry point. Libraries simply export functionality that can be used by other packages. For example:

``` go
package main

import (
	"fmt"
	"math/rand"
)

func main() {
	fmt.Println("My favorite number is", rand.Intn(10))
}
```

This program is an executable. It is a "main" package and imports from the `fmt` and `math/rand` library packages.
Assignment

Fix the bug in the code.

## `CH10-L9`

Pointer Receiver Code

Methods with pointer receivers don't require that a pointer is used to call the method. The pointer will automatically be derived from the value.

``` go
type circle struct {
	x int
	y int
    radius int
}

func (c *circle) grow() {
    c.radius *= 2
}

func main() {
    c := circle{
        x: 1,
        y: 2,
        radius: 4,
    }

    // notice c is not a pointer in the calling function
    // but the method still gains access to a pointer to c
    c.grow()
    fmt.Println(c.radius)
    // prints 8
}
```

Assignment

Fix the bug in the code so that `setMessage` sets the message field of the given email struct, and the new value persists outside the scope of the `setMessage` method.

## `CH9-L1`

Maps

Maps are similar to JavaScript objects, Python dictionaries, and Ruby hashes. Maps are a data structure that provides key->value mapping.

The zero value of a map is nil.

We can create a map by using a literal or by using the make() function:

``` go
ages := make(map[string]int)
ages["John"] = 37
ages["Mary"] = 24
ages["Mary"] = 21 // overwrites 24

ages = map[string]int{
  "John": 37,
  "Mary": 21,
}
```

The `len()` function works on a map, it returns the total number of key/value pairs.

``` go
ages = map[string]int{
  "John": 37,
  "Mary": 21,
}
fmt.Println(len(ages)) // 2
```

Assignment

We can speed up our contact-info lookups by using a map!

    Key-based map lookup: O(1)
    Slice brute-force search: O(n)

Complete the `getUserMap` function. It takes a slice of names and a slice of phone numbers, and returns a map of name -> user structs and an error. A user struct just contains a user's name and phone number. The first element in the names slice pairs with the first phone number, and so on.

If the length of names and `phoneNumbers` is not equal, return an error with the string "invalid sizes".

## `CH8-L19`

Message Tagger

`Textio` needs a way to tag messages based on specific criteria.

Assignment

- Complete the `tagMessages` function. It should take a slice of sms messages, and a function (that takes an sms as input and returns a slice of strings) as inputs. And it should return a slice of sms messages.
    - It should loop through each message and set the tags to the result of the passed in function.
    - Be sure to modify the messages of the original slice using bracket notation messages[i].
    - Ensure the tags field contains an initialized slice. No nil slices.
- Complete the tagger function. It should take an sms message and return a slice of strings.
    - For any message that contains "urgent" (regardless of casing) in the content, the Urgent tag should be applied first.
    - For any message that contains "sale" (regardless of casing), the Promo tag should be applied second.

Regardless of casing just means that even `"uRGent"` or `"SALE"` should trigger the tag.

Example usage:

``` go
messages := []sms{
	{id: "001", content: "Urgent! Last chance to see!"},
	{id: "002", content: "Big sale on all items!"},
	// Additional messages...
}
taggedMessages := tagMessages(messages, tagger)
// `taggedMessages` will now have tags based on the content.
// 001 = [Urgent]
// 002 = [Promo]
```


## `CH8-L17`

Message Filter

Textio is introducing a feature that allows users to filter their messages based on specific criteria. For this feature, messages are categorized into three types: TextMessage, MediaMessage, and LinkMessage. Users can filter their messages to view only the types they are interested in.
Assignment

Your task is to implement a function that filters a slice of messages based on the message type.

Complete the filterMessages function. It should take a slice of Message interfaces and a string indicating the desired type ("text", "media", or "link"). It should return a new slice of Message interfaces containing only messages of the specified type.

## `CH7-L6`

Connections

`Textio` has group chats that make communicating with multiple people much more efficient–if the chat doesn't descend into chaos. Instead of sending the message multiple times to individual people, you send one message to all of them at once.

Assignment

Complete the `countConnections` function that takes an integer `groupSize` representing the number of people in the group chat and returns an integer representing the number of connections between them. For each additional person in the group, the number of new connections continues to grow. Use a for loop to accumulate the number of connections instead of directly using a mathematical formula.

To make sure you’re picturing it right:

    If there are two people, how many possible connections exist between them?
    If you add a third person, how many new connections are created with the rest?

## `CH7-L5`

Continue & Break

Whenever we want to change the control flow of a loop we can use the continue and break keywords.

`continue`

The continue keyword stops the current iteration of a loop and continues to the next iteration. `continue` is a powerful way to use the guard clause pattern within loops.

``` go
for i := 0; i < 10; i++ {
  if i % 2 == 0 {
    continue
  }
  fmt.Println(i)
}
// 1
// 3
// 5
// 7
// 9
```

`break`

The break keyword stops the current iteration of a loop and exits the loop.

``` go
for i := 0; i < 10; i++ {
  if i == 5 {
    break
  }
  fmt.Println(i)
}
// 0
// 1
// 2
// 3
// 4
```

Assignment

As an Easter egg, we decided to reward our users with a free text message if they send a prime number of text messages this year.

Complete the `printPrimes` function. It should print all the prime numbers up to and including max. It should skip any numbers that are not prime.

Here's the pseudocode:

```
printPrimes(max):
  for n in range(2, max+1):
    if n is 2:
      n is prime, print it
    if n is even:
      n is not prime, skip to next n
    for i in range (3, sqrt(n), 2):
      if n can be evenly divided by i:
        n is not prime, skip to next n
    n is prime, print it
```

Breakdown

    We skip even numbers because they can't be prime
    We only check up to the square root of n. A factor higher than the square root of n must multiply with a factor lower than the square root of n, meaning we only need to check up to the square root of n for potential factors.
        In your code, you can set the stop condition as i * i <= n
    We start checking at 2 because 1 is not prime

This lesson is graded based on the output of your program, so don't leave any debugging print statements in your code.
Example Output

For the first test case, prime number up to 10:

```
Primes up to 10:
2
3
5
7
===============================================================
```

We only want you to print the numbers themselves, not the headings and delimiter, they are already handled for you in the test code.

Tip

  For the inner loop when a number has a factor, you should use the break keyword to exit the loop early.

## `CH6-L9`

User Input

In `Textio`, users can set their profile status to communicate their current activity to those that choose to read it... However, there are some restrictions on what these statuses can contain. Your task is to implement a function that validates a user's status update. The status update cannot be empty and must not exceed 140 characters.

Assignment

Complete the `validateStatus` function. It should return an error when the status update violates any of the rules:

- If the status is empty, return an error that reads status cannot be empty.
- If the status exceeds 140 characters, return an error that says status exceeds 140 characters.

## `CH5-L17`

Process Notifications

`Textio` now has a system to process different types of notifications: direct messages, group messages, and system alerts. Each notification type has a unique way of calculating its importance score based on user interaction and content.

Assignment

- [ ] Implement the importance methods for each message type. They should return the importance score for each message type.
    - [ ] For a `directMessage` the importance score is based on if the message `isUrgent` or not. If it is urgent, the importance score is 50 otherwise the importance score is equal to the DM's `priorityLevel`.
    - [ ] For a `groupMessage` the importance score is based on the message's `priorityLevel`
    - [ ] All `systemAlert` messages should return a 100 importance score.
- [ ] Complete the `processNotification` function. It should identify the type and return different values for each type
    - [ ] For a `directMessage`, return the sender's username and importance score.
    - [ ] For a `groupMessage`, return the group's name and the importance score.
    - [ ] For a `systemAlert`, return the alert code and the importance score.
    - [ ] If the notification does not match any known type, return an empty string and a score of 0.

## `CH5-L16`

Message Formatter

As `Textio` evolves, the team has decided to introduce a new feature for custom message formats. Depending on the user's preferences, messages can be sent in different formats, such as plain text, markdown, code, or even encrypted text. To efficiently manage this, you'll implement a system using interfaces.

Assignment

- Implement the formatter interface with a method format that returns a formatted string.
- Define structs that satisfy the formatter interface: plainText, bold, code.
   - The structs must all have a message field of type string

- `plainText` should return the message as is.
- `bold` should wrap the message in two asterisks (**) to simulate bold text (e.g., **message**).
- `code` should wrap the message in a single backtick (\`) to simulate code block (e.g., `message`)

## `CH5-L12`

Clean Interfaces

Writing clean interfaces is hard. Frankly, any time you’re dealing with abstractions in code, the simple can become complex very quickly if you’re not careful. Let’s go over some rules of thumb for keeping interfaces clean.

1. Keep Interfaces Small

If there is only one piece of advice that you take away from this lesson, make it this: keep interfaces small! Interfaces are meant to define the minimal behavior necessary to accurately represent an idea or concept.

Here is an example from the standard HTTP package of a larger interface that’s a good example of defining minimal behavior:

``` go
type File interface {
    io.Closer
    io.Reader
    io.Seeker
    Readdir(count int) ([]os.FileInfo, error)
    Stat() (os.FileInfo, error)
}
```

Any type that satisfies the interface’s behaviors can be considered by the HTTP package as a File. This is convenient because the HTTP package doesn't need to know if it’s dealing with a file on disk, a network buffer, or a simple []byte.

2. Interfaces Should Have No Knowledge of Satisfying Types

An interface should define what is necessary for other types to classify as a member of that interface. They shouldn't be aware of any types that happen to satisfy the interface at design time.

For example, let’s assume we are building an interface to describe the components necessary to define a car.

``` go
type car interface {
	Color() string
	Speed() int
	IsFiretruck() bool
}
```

Color() and Speed() make perfect sense. They are methods confined to the scope of a car. IsFiretruck() is an anti-pattern. We are forcing all cars to declare whether or not they are firetrucks. In order for this pattern to make any amount of sense, we would need a whole list of possible subtypes. IsPickup(), IsSedan(), IsTank()… where does it end??

Instead, the developer should have relied on the native functionality of type assertion to derive the underlying type when given an instance of the car interface. Or, if a sub-interface is needed, it can be defined as:

``` go
type firetruck interface {
	car
	HoseLength() int
}
```

Which inherits the required methods from car as an embedded interface and adds one additional required method to make the car a firetruck.

3. Interfaces Are Not Classes

    Interfaces are not classes, they are slimmer.
    Interfaces don't have constructors or deconstructors that require that data is created or destroyed.
    Interfaces aren't hierarchical by nature, though there is syntactic sugar to create interfaces that happen to be supersets of other interfaces.
    Interfaces define function signatures, but not underlying behavior. Making an interface often won't DRY up your code in regards to struct methods. For example, if five types satisfy the fmt.Stringer interface, they all need their own version of the String() function.

Optional: Further Reading

Best Practices for Interfaces in Go

## `CH5-L11`

Type Switches

A type switch makes it easy to do several type assertions in a series.

A type switch is similar to a regular switch statement, but the cases specify types instead of values.

``` go
func printNumericValue(num interface{}) {
	switch v := num.(type) {
	case int:
		fmt.Printf("%T\n", v)
	case string:
		fmt.Printf("%T\n", v)
	default:
		fmt.Printf("%T\n", v)
	}
}

func main() {
	printNumericValue(1)
	// prints "int"

	printNumericValue("1")
	// prints "string"

	printNumericValue(struct{}{})
	// prints "struct {}"
}

fmt.Printf("%T\n", v) prints the type of a variable.
```

Assignment

After submitting our last snippet of code for review, a more experienced gopher told us to use a type switch instead of successive assertions. Let's make that improvement!

Implement the `getExpenseReport` function using a type switch.

- [ ] If the expense is an email, return the email's `toAddress` and the cost of the email.
- [ ] If the expense is an `sms`, return the `sms's` `toPhoneNumber` and its cost.
- [ ] If the expense has any other underlying type, return an empty string and 0.0 for the cost.

## `CH5-L10`

Type Assertions in Go

When working with interfaces in Go, every once-in-awhile you'll need access to the underlying type of an interface value. You can cast an interface to its underlying type using a type assertion.

The example below shows how to safely access the radius field of `s` when `s` is an unknown type:

- We want to check if `s` is a circle in order to cast it into its underlying concrete type
- We know `s` is an instance of the shape interface, but we do not know if it'`s` also a circle
- `c` is a new circle struct cast from `s`
- `ok` is true if `s` is indeed a circle, or false if `s` is NOT a circle

``` go
type shape interface {
	area() float64
}

type circle struct {
	radius float64
}

c, ok := s.(circle)
if !ok {
	// log an error if s isn't a circle
	log.Fatal("s is not a circle")
}

radius := c.radius
```

Assignment

Implement the `getExpenseReport` function.

- [ ] If the expense is an email, return the email's `toAddress` and the cost of the email.
- [ ] If the expense is an `sms`, return the `sms's` `toPhoneNumber` and its cost.
- [ ] If the expense has any other underlying type, return an empty string and 0.0 for the cost.

## `CH5-L1`

Interfaces in Go

Interfaces allow you to focus on what a type does rather than how it's built. They can help you write more flexible and reusable code by defining behaviors (like methods) that different types can share. This makes it easy to swap out or update parts of your code without changing everything else.

Interfaces are just collections of method signatures. A type "implements" an interface if it has methods that match the interface's method signatures.

In the following example, a "shape" must be able to return its area and perimeter. Both `rect` and `circle` fulfill the interface.

``` go
type shape interface {
  area() float64
  perimeter() float64
}

type rect struct {
    width, height float64
}
func (r rect) area() float64 {
    return r.width * r.height
}
func (r rect) perimeter() float64 {
    return 2*r.width + 2*r.height
}

type circle struct {
    radius float64
}
func (c circle) area() float64 {
    return math.Pi * c.radius * c.radius
}
func (c circle) perimeter() float64 {
    return 2 * math.Pi * c.radius
}
```

When a type implements an interface, it can then be used as that interface type.

``` go
func printShapeData(s shape) {
	fmt.Printf("Area: %v - Perimeter: %v\n", s.area(), s.perimeter())
}
```

Because we say the input is of type shape, we know that any argument must implement the `.area()` and `.perimeter()` methods.

As an example, because the empty interface doesn't require a type to have any methods at all, every type automatically implements the empty interface, written as:

interface{}

Assignment

The `birthdayMessage` and `sendingReport` structs already have implementations of the `getMessage` method. The `getMessage` method returns a string, and any type that implements the method can be considered a message (meaning it implements the message interface).

- [ ] Add the `getMessage()` method signature as a requirement on the message interface.
- [ ] Complete the `sendMessage` function. It should return:
    - [ ] The content of the message.
    - [ ] The cost of the message, which is the length of the message multiplied by 3.

Notice that your code doesn't care at all about whether a specific message is a `birthdayMessage` or a `sendingReport`!

Tip

The length of a string can be obtained using the `len` function, which returns the number of bytes.

``` go
s := "Hello, World!"
fmt.Println(len(s))
// 13
```


## `CH3-L17`

Defer

The defer keyword is a fairly unique feature of Go. It allows a function to be executed automatically just before its enclosing function returns. The deferred call's arguments are evaluated immediately, but the function call is not executed until the surrounding function returns.

Deferred functions are typically used to clean up resources that are no longer being used. Often to close database connections, file handlers and the like.

For example:

``` go
func GetUsername(dstName, srcName string) (username string, err error) {
	// Open a connection to a database
	conn, _ := db.Open(srcName)

	// Close the connection *anywhere* the GetUsername function returns
	defer conn.Close()

	username, err = db.FetchUser()
	if err != nil {
		// The defer statement is auto-executed if we return here
		return "", err
	}

	// The defer statement is auto-executed if we return here
	return username, nil
}
```

In the above example, the conn.Close() function is not called here:

``` go
defer conn.Close()
```

It's called:

``` go
// here
return "", err
// or here
return username, nil
```

Depending on whether the `FetchUser` function errored. (We'll cover errors later).

Defer is a great way to make sure that something happens before a function exits, even if there are multiple return statements, a common occurrence in Go.

Assignment

Complete the bootup function.

- [ ] Be sure to print the following string just before the bootup function returns:

`TEXTIO BOOTUP DONE`

- [ ] Use defer so that you only have to write this message once instead of before each return statement. The message should be printed on its own newline.

## `CH3-L18`

Anonymous Functions

Anonymous functions are true to form in that they have no name. They're useful when defining a function that will only be used once or to create a quick closure.

Let's say we have a function conversions that accepts another function, converter as input:

``` go
func conversions(converter func(int) int, x, y, z int) (int, int, int) {
	convertedX := converter(x)
	convertedY := converter(y)
	convertedZ := converter(z)
	return convertedX, convertedY, convertedZ
}
```

We could define a function normally and then pass it in by name... but it's usually easier to just define it anonymously:

``` go
func double(a int) int {
    return a + a
}

func main() {
    // using a named function
	newX, newY, newZ := conversions(double, 1, 2, 3)
	// newX is 2, newY is 4, newZ is 6

    // using an anonymous function
	newX, newY, newZ = conversions(func(a int) int {
	    return a + a
	}, 1, 2, 3)
	// newX is 2, newY is 4, newZ is 6
}
```

Assignment

Complete the `printReports` function. It takes as input a sequence of messages, intro, body, outro. It should call `printCostReport` once for each message.

For each call of `printCostReport`, give it an anonymous function that returns the cost of a message as an integer. Here are the costs:

- Intro: 2x the message length
- Body: 3x the message length
- Outro: 4x the message length

Use the built-in len() function to get the length of a string:

``` go
helloLen := len("hello")
// helloLen = 5
```

## `CH3-L15`

Functions As Values

Go supports first-class and higher-order functions, which are just fancy ways of saying "functions as values". Functions are just another type -- like ints and strings and bools.

Let's assume we have two simple functions:

``` go
func add(x, y int) int {
	return x + y
}

func mul(x, y int) int {
	return x * y
}
```

We can create a new aggregate function that accepts a function as its 4th argument:

``` go
func aggregate(a, b, c int, arithmetic func(int, int) int) int {
  firstResult := arithmetic(a, b)
  secondResult := arithmetic(firstResult, c)
  return secondResult
}
```

It calls the given arithmetic function (which could be add or mul, or any other function that accepts two ints and returns an int) and applies it to three inputs instead of two. It can be used like this:

``` go
func main() {
	sum := aggregate(2, 3, 4, add)
	// sum is 9
	product := aggregate(2, 3, 4, mul)
	// product is 24
}
```

Assignment

Complete the reformat function. It takes a message string and a formatter function as input:

- [ ] Apply the given formatter three times to the message
- [ ] Add a prefix of TEXTIO: to the result
- [ ] Return the final string

For example, if the message is "General Kenobi" and the formatter adds a period to the end of the string, the final result should be

`TEXTIO: General Kenobi...`
