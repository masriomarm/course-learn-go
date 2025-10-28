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
