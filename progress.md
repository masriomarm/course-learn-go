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
