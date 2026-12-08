// ---------- 1. Domain classes with null safety ----------
data class Product(
    val name: String,
    val category: String,
    val price: Double,
    val stock: Int,
    val brand: String? = null          // may be missing
)

class Catalogue(private val products: List<Product>) {
    fun all(): List<Product> = products
    fun find(name: String): Product? = products.find { it.name.equals(name, ignoreCase = true) }
}

// ---------- 3. Extension functions ----------
fun Product.stockValue(): Double = price * stock

fun Product.label(): String = "$name (${brand ?: "No brand"})"

fun List<Product>.totalValue(): Double =
    map { it.stockValue() }.reduceOrNull { sum, value -> sum + value } ?: 0.0

// ---------- 4. A small DSL for reports ----------
class Report {
    private val text = StringBuilder()

    fun line(content: String) {
        text.appendLine(content)
    }

    fun section(heading: String, block: Report.() -> Unit) {
        text.appendLine("\n== $heading ==")
        block()
    }

    fun build(): String = text.toString()
}

fun report(title: String, block: Report.() -> Unit): String {
    val r = Report()
    r.line("***** $title *****")
    r.block()
    return r.build()
}

// ---------- Main program ----------
fun main() {
    val catalogue = Catalogue(
        listOf(
            Product("Laptop", "Electronics", 55000.0, 4, "Dell"),
            Product("Mouse", "Electronics", 500.0, 20),
            Product("Chair", "Furniture", 2500.0, 0, "Nilkamal"),
            Product("Desk", "Furniture", 4000.0, 3)
        )
    )
    val products = catalogue.all()

    // ---------- 2. Functional transformations ----------
    val inStock = products.filter { it.stock > 0 }
    val names = products.map { it.name }
    val byCategory = products.groupBy { it.category }

    val output = report("Product Catalogue Report") {
        section("All products") {
            line(names.joinToString())
        }
        section("In stock") {
            inStock.forEach { line("${it.label()} - Rs ${it.price} x ${it.stock}") }
        }
        section("Value by category") {
            byCategory.forEach { (category, items) ->
                line("$category: Rs ${items.totalValue()}")
            }
        }
        section("Search") {
            for (name in listOf("Mouse", "Phone")) {
                val found = catalogue.find(name)
                line("$name: ${found?.label() ?: "not found"}")
            }
        }
        section("Total") {
            line("Stock value: Rs ${products.totalValue()}")
        }
    }

    println(output)
}
