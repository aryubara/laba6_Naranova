package main

import (
	"bufio"
	"database/sql"
	"fmt"
	"os"
	"strconv"
	"strings"
)

var stdinReader = bufio.NewReader(os.Stdin)

// Защита от дурака: читаем целое число в диапазоне [minVal; maxVal]
func readIntInRange(prompt string, minVal, maxVal int) int {
	for {
		fmt.Print(prompt)
		line, err := stdinReader.ReadString('\n')
		if err != nil && len(line) == 0 {
			continue
		}

		trimmed := strings.TrimSpace(line)
		value, err := strconv.Atoi(trimmed)
		if err != nil {
			fmt.Printf("Ошибка: нужно ввести целое число (например, %d). Попробуйте снова.\n", minVal)
			continue
		}

		if value < minVal || value > maxVal {
			fmt.Printf("Ошибка: число должно быть от %d до %d. Попробуйте снова.\n", minVal, maxVal)
			continue
		}

		return value
	}
}

// Защита от дурака: не пустая строка
func readNonEmptyLine(prompt string) string {
	for {
		fmt.Print(prompt)
		line, err := stdinReader.ReadString('\n')
		if err != nil && len(line) == 0 {
			continue
		}

		line = strings.TrimRight(line, "\r\n")
		if strings.TrimSpace(line) == "" {
			fmt.Println("Ошибка: строка не может быть пустой. Попробуйте снова.")
			continue
		}

		return line
	}
}

func printCustomers(db *sql.DB) {
	rows, err := db.Query("SELECT customer_id, full_name, phone, bonus_points FROM customers ORDER BY customer_id")
	if err != nil {
		fmt.Println("Ошибка запроса:", err)
		return
	}
	defer rows.Close()

	fmt.Println("\n--- Клиенты ---")
	for rows.Next() {
		var customerID, bonusPoints int
		var fullName, phone string
		if err := rows.Scan(&customerID, &fullName, &phone, &bonusPoints); err != nil {
			fmt.Println("Ошибка чтения строки:", err)
			return
		}
		fmt.Printf("[%d] %s | тел: %s | бонусы: %d\n", customerID, fullName, phone, bonusPoints)
	}
}

func printBaristas(db *sql.DB) {
	rows, err := db.Query("SELECT barista_id, full_name, shift_role FROM baristas ORDER BY barista_id")
	if err != nil {
		fmt.Println("Ошибка запроса:", err)
		return
	}
	defer rows.Close()

	fmt.Println("\n--- Бариста ---")
	for rows.Next() {
		var baristaID int
		var fullName, shiftRole string
		if err := rows.Scan(&baristaID, &fullName, &shiftRole); err != nil {
			fmt.Println("Ошибка чтения строки:", err)
			return
		}
		fmt.Printf("[%d] %s (%s)\n", baristaID, fullName, shiftRole)
	}
}

func printMenu(db *sql.DB) {
	rows, err := db.Query("SELECT item_id, title, category, price FROM menu_items ORDER BY item_id")
	if err != nil {
		fmt.Println("Ошибка запроса:", err)
		return
	}
	defer rows.Close()

	fmt.Println("\n--- Меню ---")
	for rows.Next() {
		var itemID int
		var title, category, price string
		if err := rows.Scan(&itemID, &title, &category, &price); err != nil {
			fmt.Println("Ошибка чтения строки:", err)
			return
		}
		fmt.Printf("[%d] %s (%s) — %s руб.\n", itemID, title, category, price)
	}
}

func printOrders(db *sql.DB) {
	rows, err := db.Query(
		"SELECT o.order_id, c.full_name AS customer, b.full_name AS barista, o.status " +
			"FROM orders o " +
			"JOIN customers c ON o.customer_id = c.customer_id " +
			"JOIN baristas b ON o.barista_id = b.barista_id " +
			"ORDER BY o.order_id",
	)
	if err != nil {
		fmt.Println("Ошибка запроса:", err)
		return
	}
	defer rows.Close()

	fmt.Println("\n--- Заказы ---")
	for rows.Next() {
		var orderID int
		var customer, barista, status string
		if err := rows.Scan(&orderID, &customer, &barista, &status); err != nil {
			fmt.Println("Ошибка чтения строки:", err)
			return
		}
		fmt.Printf("Заказ #%d | клиент: %s | бариста: %s | статус: %s\n", orderID, customer, barista, status)
	}
}

// Создание нового заказа
func addOrderInteractive(db *sql.DB) {
	printCustomers(db)
	customerID := readIntInRange("Введите ID клиента: ", 1, 1000000)

	printBaristas(db)
	baristaID := readIntInRange("Введите ID бариста: ", 1, 1000000)

	printMenu(db)
	itemID := readIntInRange("Введите ID позиции меню: ", 1, 1000000)
	quantity := readIntInRange("Введите количество (1..100): ", 1, 100)

	tx, err := db.Begin()
	if err != nil {
		fmt.Printf("Ошибка при добавлении заказа: %v\n", err)
		return
	}
	defer tx.Rollback()

	var exists int
	if err := tx.QueryRow("SELECT 1 FROM customers WHERE customer_id = $1", customerID).Scan(&exists); err == sql.ErrNoRows {
		fmt.Printf("Ошибка: клиента с ID %d не существует. Заказ отменён.\n", customerID)
		return
	} else if err != nil {
		fmt.Printf("Ошибка при добавлении заказа: %v\n", err)
		return
	}

	if err := tx.QueryRow("SELECT 1 FROM baristas WHERE barista_id = $1", baristaID).Scan(&exists); err == sql.ErrNoRows {
		fmt.Printf("Ошибка: бариста с ID %d не существует. Заказ отменён.\n", baristaID)
		return
	} else if err != nil {
		fmt.Printf("Ошибка при добавлении заказа: %v\n", err)
		return
	}

	if err := tx.QueryRow("SELECT 1 FROM menu_items WHERE item_id = $1", itemID).Scan(&exists); err == sql.ErrNoRows {
		fmt.Printf("Ошибка: позиции меню с ID %d не существует. Заказ отменён.\n", itemID)
		return
	} else if err != nil {
		fmt.Printf("Ошибка при добавлении заказа: %v\n", err)
		return
	}

	var orderID int
	err = tx.QueryRow(
		"INSERT INTO orders (customer_id, barista_id, status) "+
			"VALUES ($1, $2, 'оплачен') RETURNING order_id",
		customerID, baristaID,
	).Scan(&orderID)
	if err != nil {
		fmt.Printf("Ошибка при добавлении заказа: %v\n", err)
		return
	}

	_, err = tx.Exec(
		"INSERT INTO order_items (order_id, item_id, quantity) "+
			"VALUES ($1, $2, $3)",
		orderID, itemID, quantity,
	)
	if err != nil {
		fmt.Printf("Ошибка при добавлении заказа: %v\n", err)
		return
	}

	if err := tx.Commit(); err != nil {
		fmt.Printf("Ошибка при добавлении заказа: %v\n", err)
		return
	}

	fmt.Printf("Успешно создан заказ #%d!\n", orderID)
}

// Изменить статус
func updateOrderStatusInteractive(db *sql.DB) {
	printOrders(db)
	orderID := readIntInRange("Введите ID заказа для смены статуса: ", 1, 1000000)

	fmt.Println("Выберите новый статус:")
	fmt.Println("1 - оплачен")
	fmt.Println("2 - отменён")
	fmt.Println("3 - в процессе")
	choice := readIntInRange("Ваш выбор (1-3): ", 1, 3)

	newStatus := "оплачен"
	if choice == 2 {
		newStatus = "отменён"
	} else if choice == 3 {
		newStatus = "в процессе"
	}

	tx, err := db.Begin()
	if err != nil {
		fmt.Printf("Ошибка при обновлении статуса: %v\n", err)
		return
	}
	defer tx.Rollback()

	var updatedID int
	err = tx.QueryRow(
		"UPDATE orders SET status = $1 WHERE order_id = $2 RETURNING order_id",
		newStatus, orderID,
	).Scan(&updatedID)
	if err == sql.ErrNoRows {
		fmt.Printf("Ошибка: заказ #%d не найден.\n", orderID)
		return
	} else if err != nil {
		fmt.Printf("Ошибка при обновлении статуса: %v\n", err)
		return
	}

	if err := tx.Commit(); err != nil {
		fmt.Printf("Ошибка при обновлении статуса: %v\n", err)
		return
	}

	fmt.Printf("Статус заказа #%d изменён на '%s'.\n", orderID, newStatus)
}

// Запрос 1: Внутреннее соединение (JOIN) с фильтрацией по статусу (WHERE)
func query1PaidOrders(db *sql.DB) {
	fmt.Println("\n--- Запрос 1. Оплаченные заказы (INNER JOIN + WHERE) ---")
	rows, err := db.Query(
		"SELECT o.order_id, c.full_name AS customer, b.full_name AS barista " +
			"FROM orders o " +
			"JOIN customers c ON o.customer_id = c.customer_id " +
			"JOIN baristas b ON o.barista_id = b.barista_id " +
			"WHERE o.status = 'оплачен' ORDER BY o.order_id",
	)
	if err != nil {
		fmt.Println("Ошибка запроса:", err)
		return
	}
	defer rows.Close()

	for rows.Next() {
		var orderID int
		var customer, barista string
		if err := rows.Scan(&orderID, &customer, &barista); err != nil {
			fmt.Println("Ошибка чтения строки:", err)
			return
		}
		fmt.Printf("Заказ #%d | клиент: %s | бариста: %s\n", orderID, customer, barista)
	}
}

// Запрос 2: Левое внешнее соединение (LEFT JOIN) — выводит всех клиентов, даже без заказов
func query2CustomersLeftJoin(db *sql.DB) {
	fmt.Println("\n--- Запрос 2. Клиенты и их заказы (LEFT JOIN) ---")
	rows, err := db.Query(
		"SELECT c.full_name, o.order_id " +
			"FROM customers c " +
			"LEFT JOIN orders o ON c.customer_id = o.customer_id " +
			"ORDER BY c.customer_id",
	)
	if err != nil {
		fmt.Println("Ошибка запроса:", err)
		return
	}
	defer rows.Close()

	for rows.Next() {
		var fullName string
		var orderID sql.NullInt64
		if err := rows.Scan(&fullName, &orderID); err != nil {
			fmt.Println("Ошибка чтения строки:", err)
			return
		}
		orderStr := "нет"
		if orderID.Valid {
			orderStr = strconv.FormatInt(orderID.Int64, 10)
		}
		fmt.Printf("%s -> заказ: %s\n", fullName, orderStr)
	}
}

// Запрос 3: Подсчёт итоговой стоимости каждого заказа (SUM + GROUP BY)
func query3OrderTotals(db *sql.DB) {
	fmt.Println("\n--- Запрос 3. Сумма по каждому заказу (SUM + GROUP BY) ---")
	rows, err := db.Query(
		"SELECT oi.order_id, SUM(m.price * oi.quantity) AS total_amount " +
			"FROM order_items oi " +
			"JOIN menu_items m ON oi.item_id = m.item_id " +
			"GROUP BY oi.order_id ORDER BY oi.order_id",
	)
	if err != nil {
		fmt.Println("Ошибка запроса:", err)
		return
	}
	defer rows.Close()

	for rows.Next() {
		var orderID int
		var totalAmount string
		if err := rows.Scan(&orderID, &totalAmount); err != nil {
			fmt.Println("Ошибка чтения строки:", err)
			return
		}
		fmt.Printf("Заказ #%d | сумма: %s руб.\n", orderID, totalAmount)
	}
}

// Запрос 4: Фильтрация сгруппированных данных через HAVING (продано >= 2 шт.)
func query4PopularItems(db *sql.DB) {
	fmt.Println("\n--- Запрос 4. Популярные позиции, продано >= 2 шт. (HAVING) ---")
	rows, err := db.Query(
		"SELECT m.title, SUM(oi.quantity) AS total_qty " +
			"FROM order_items oi " +
			"JOIN menu_items m ON oi.item_id = m.item_id " +
			"GROUP BY m.title HAVING SUM(oi.quantity) >= 2 ORDER BY total_qty DESC",
	)
	if err != nil {
		fmt.Println("Ошибка запроса:", err)
		return
	}
	defer rows.Close()

	for rows.Next() {
		var title string
		var totalQty int
		if err := rows.Scan(&title, &totalQty); err != nil {
			fmt.Println("Ошибка чтения строки:", err)
			return
		}
		fmt.Printf("%s — %d шт.\n", title, totalQty)
	}
}

// Запрос 5: Агрегатные функции AVG (среднее с округлением) и COUNT (количество) по категориям
func query5AvgPriceByCategory(db *sql.DB) {
	fmt.Println("\n--- Запрос 5. Средняя цена по категориям (AVG + COUNT) ---")
	rows, err := db.Query(
		"SELECT category, ROUND(AVG(price), 2) AS avg_price, COUNT(*) AS cnt " +
			"FROM menu_items GROUP BY category ORDER BY category",
	)
	if err != nil {
		fmt.Println("Ошибка запроса:", err)
		return
	}
	defer rows.Close()

	for rows.Next() {
		var category, avgPrice string
		var cnt int
		if err := rows.Scan(&category, &avgPrice, &cnt); err != nil {
			fmt.Println("Ошибка чтения строки:", err)
			return
		}
		fmt.Printf("%s | ср. цена: %s | позиций: %d\n", category, avgPrice, cnt)
	}
}

// Запрос 6: Использование вложенного подзапроса в условии WHERE
func query6ItemsAboveAvgPrice(db *sql.DB) {
	fmt.Println("\n--- Запрос 6. Позиции дороже средней цены (Подзапрос) ---")
	rows, err := db.Query(
		"SELECT title, price FROM menu_items " +
			"WHERE price > (SELECT AVG(price) FROM menu_items) ORDER BY price DESC",
	)
	if err != nil {
		fmt.Println("Ошибка запроса:", err)
		return
	}
	defer rows.Close()

	for rows.Next() {
		var title, price string
		if err := rows.Scan(&title, &price); err != nil {
			fmt.Println("Ошибка чтения строки:", err)
			return
		}
		fmt.Printf("%s — %s руб.\n", title, price)
	}
}

// Запрос 7: Полное внешнее соединение (FULL JOIN) бариста и заказов
func query7BaristasFullJoin(db *sql.DB) {
	fmt.Println("\n--- Запрос 7. Бариста и заказы (FULL JOIN) ---")
	rows, err := db.Query(
		"SELECT b.full_name AS barista, o.order_id " +
			"FROM baristas b FULL JOIN orders o ON b.barista_id = o.barista_id " +
			"ORDER BY b.barista_id NULLS LAST, o.order_id",
	)
	if err != nil {
		fmt.Println("Ошибка запроса:", err)
		return
	}
	defer rows.Close()

	for rows.Next() {
		var barista sql.NullString
		var orderID sql.NullInt64
		if err := rows.Scan(&barista, &orderID); err != nil {
			fmt.Println("Ошибка чтения строки:", err)
			return
		}
		baristaStr := "не указан"
		if barista.Valid {
			baristaStr = barista.String
		}
		orderStr := "нет"
		if orderID.Valid {
			orderStr = strconv.FormatInt(orderID.Int64, 10)
		}
		fmt.Printf("Бариста: %s | заказ: %s\n", baristaStr, orderStr)
	}
}

// Запрос 8: Выручка бариста только по оплаченным заказам (CASE) с заменой NULL на 0 (COALESCE)
func query8RevenueByBarista(db *sql.DB) {
	fmt.Println("\n--- Запрос 8. Выручка по бариста (LEFT JOIN + CASE + COALESCE) ---")
	rows, err := db.Query(
		"SELECT b.full_name, " +
			"COALESCE(SUM(CASE WHEN o.status = 'оплачен' THEN m.price * oi.quantity ELSE 0 END), 0) AS revenue " +
			"FROM baristas b " +
			"LEFT JOIN orders o ON b.barista_id = o.barista_id " +
			"LEFT JOIN order_items oi ON o.order_id = oi.order_id " +
			"LEFT JOIN menu_items m ON oi.item_id = m.item_id " +
			"GROUP BY b.barista_id, b.full_name ORDER BY revenue DESC",
	)
	if err != nil {
		fmt.Println("Ошибка запроса:", err)
		return
	}
	defer rows.Close()

	for rows.Next() {
		var fullName, revenue string
		if err := rows.Scan(&fullName, &revenue); err != nil {
			fmt.Println("Ошибка чтения строки:", err)
			return
		}
		fmt.Printf("%s | выручка: %s руб.\n", fullName, revenue)
	}
}

// Запрос 9: Поиск повторяющихся имён клиентов через GROUP BY и HAVING COUNT() > 1
func query9DuplicateCustomers(db *sql.DB) {
	fmt.Println("\n--- Запрос 9. Проверка дубликатов имён клиентов (GROUP BY + HAVING) ---")
	rows, err := db.Query(
		"SELECT full_name, COUNT(*) AS cnt FROM customers GROUP BY full_name HAVING COUNT(*) > 1",
	)
	if err != nil {
		fmt.Println("Ошибка запроса:", err)
		return
	}
	defer rows.Close()

	found := false
	for rows.Next() {
		found = true
		var fullName string
		var cnt int
		if err := rows.Scan(&fullName, &cnt); err != nil {
			fmt.Println("Ошибка чтения строки:", err)
			return
		}
		fmt.Printf("Дубликат: %s (%d)\n", fullName, cnt)
	}

	if !found {
		fmt.Println("Дубликатов имён клиентов не найдено.")
	}
}

// Запрос 10: Объединение двух выборок (клиентов и бариста) в один список через UNION
func query10PeopleUnion(db *sql.DB) {
	fmt.Println("\n--- Запрос 10. Объединённый список клиентов и бариста (UNION) ---")
	rows, err := db.Query(
		"SELECT full_name, 'Клиент' AS role FROM customers " +
			"UNION " +
			"SELECT full_name, 'Бариста' AS role FROM baristas " +
			"ORDER BY full_name",
	)
	if err != nil {
		fmt.Println("Ошибка запроса:", err)
		return
	}
	defer rows.Close()

	for rows.Next() {
		var fullName, role string
		if err := rows.Scan(&fullName, &role); err != nil {
			fmt.Println("Ошибка чтения строки:", err)
			return
		}
		fmt.Printf("%s (%s)\n", fullName, role)
	}
}
