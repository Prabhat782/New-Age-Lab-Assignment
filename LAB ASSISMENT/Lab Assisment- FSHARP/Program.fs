open System
open Microsoft.Data.Sqlite

// ---------- 1. Domain model ----------
type Student = { Id: int; Name: string; Course: string; Marks: int }

type Grade =
    | Distinction
    | Pass
    | Fail

// ---------- 2. Pattern matching ----------
let gradeOf marks =
    match marks with
    | m when m >= 75 -> Distinction
    | m when m >= 40 -> Pass
    | _ -> Fail

// ---------- 3. Database (SQLite) with async ----------
let connectionString = "Data Source=students.db"

// Runs INSERT, UPDATE, DELETE or CREATE. Returns the number of rows changed.
let execute (sql: string) (parameters: (string * obj) list) =
    async {
        use conn = new SqliteConnection(connectionString)
        do! conn.OpenAsync() |> Async.AwaitTask
        use cmd = conn.CreateCommand()
        cmd.CommandText <- sql
        for name, value in parameters do
            cmd.Parameters.AddWithValue(name, value) |> ignore
        return! cmd.ExecuteNonQueryAsync() |> Async.AwaitTask
    }

let createTable () =
    execute
        "DROP TABLE IF EXISTS Students;
         CREATE TABLE Students (Id INTEGER PRIMARY KEY, Name TEXT, Course TEXT, Marks INTEGER)"
        []

// Create
let addStudent s =
    execute
        "INSERT INTO Students VALUES ($id, $name, $course, $marks)"
        [ "$id", box s.Id; "$name", box s.Name; "$course", box s.Course; "$marks", box s.Marks ]

// Read
let getStudents () =
    async {
        use conn = new SqliteConnection(connectionString)
        do! conn.OpenAsync() |> Async.AwaitTask
        use cmd = conn.CreateCommand()
        cmd.CommandText <- "SELECT Id, Name, Course, Marks FROM Students ORDER BY Id"
        use! reader = cmd.ExecuteReaderAsync() |> Async.AwaitTask
        let rows = ResizeArray<Student>()
        while reader.Read() do
            rows.Add(
                { Id = reader.GetInt32(0)
                  Name = reader.GetString(1)
                  Course = reader.GetString(2)
                  Marks = reader.GetInt32(3) })
        return List.ofSeq rows
    }

// Update
let updateMarks (id: int) (marks: int) =
    execute "UPDATE Students SET Marks = $marks WHERE Id = $id" [ "$marks", box marks; "$id", box id ]

// Delete
let deleteStudent (id: int) =
    execute "DELETE FROM Students WHERE Id = $id" [ "$id", box id ]

// ---------- Printing ----------
let printStudents title students =
    printfn "\n--- %s ---" title
    students
    |> List.iter (fun s ->
        printfn "%d  %-8s %-6s %3d  %A" s.Id s.Name s.Course s.Marks (gradeOf s.Marks))

let report action rows =
    match rows with
    | 0 -> printfn "\n%s: student not found" action
    | _ -> printfn "\n%s: success" action

// ---------- Main program ----------
let run () =
    async {
        let! _ = createTable ()

        let newStudents =
            [ { Id = 1; Name = "Amit"; Course = "BCA"; Marks = 82 }
              { Id = 2; Name = "Neha"; Course = "MCA"; Marks = 55 }
              { Id = 3; Name = "Ravi"; Course = "BCA"; Marks = 31 } ]

        for s in newStudents do
            let! rows = addStudent s
            report ("Add " + s.Name) rows

        let! students = getStudents ()
        printStudents "All students" students

        // Higher-order functions: filter and map
        students
        |> List.filter (fun s -> gradeOf s.Marks <> Fail)
        |> List.map (fun s -> s.Name)
        |> String.concat ", "
        |> printfn "\nPassed students: %s"

        let! updated = updateMarks 3 48
        report "Update Ravi" updated

        let! deleted = deleteStudent 2
        report "Delete Neha" deleted

        let! missing = deleteStudent 99
        report "Delete ID 99" missing

        let! finalList = getStudents ()
        printStudents "Final records" finalList
    }

[<EntryPoint>]
let main _ =
    run () |> Async.RunSynchronously
    0
