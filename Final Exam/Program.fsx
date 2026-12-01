let applyTwice f x = f (f x)

let result = applyTwice (fun x -> x * 3) 5
printfn "applyTwice result: %d" result

let add x y = x + y
let addTen = add 10

let added = List.map addTen [1; 2; 3]
printfn "addTen on list: %A" added

let total =
    [1 .. 6]
    |> List.filter (fun x -> x % 2 <> 0)
    |> List.map (fun x -> x * x)
    |> List.sum

printfn "sum of squares of odd numbers: %d" total