package main

import (
	"fmt"
	"os"
)

func printMenuOptions() {
	fmt.Print(`
========== КОФЕЙНЯ: МЕНЮ ==========
--- Действия с программой ---
1.  Показать клиентов
2.  Показать бариста и меню
3.  Показать все заказы
4.  Добавить новый заказ
5.  Изменить статус заказа
--- Аналитические запросы к БД ---
6.  [Запрос 1]  Оплаченные заказы (JOIN + WHERE)
7.  [Запрос 2]  Клиенты и их заказы (LEFT JOIN)
8.  [Запрос 3]  Сумма по каждому заказу (SUM + GROUP BY)
9.  [Запрос 4]  Популярные позиции >= 2 шт. (HAVING)
10. [Запрос 5]  Средняя цена по категориям (AVG + COUNT)
11. [Запрос 6]  Позиции дороже средней цены (Подзапрос)
12. [Запрос 7]  Бариста и заказы (FULL JOIN)
13. [Запрос 8]  Выручка по бариста (CASE + COALESCE)
14. [Запрос 9]  Поиск дубликатов клиентов (HAVING COUNT > 1)
15. [Запрос 10] Общий список клиентов и бариста (UNION)
-----------------------------------
0.  Выход
===================================
`)
}

func main() {
	connStr := "host=localhost port=5432 dbname=coffee_shop_db user=postgres password=postgres sslmode=disable"

	db, err := connectToDb(connStr)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Критическая ошибка: %v\n", err)
		os.Exit(1)
	}
	defer db.Close()

	initTx, err := db.Begin()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Критическая ошибка: %v\n", err)
		os.Exit(1)
	}
	_, err = initTx.Exec(
		"UPDATE orders SET status = CASE status " +
			"WHEN 'paid' THEN 'оплачен' " +
			"WHEN 'cancelled' THEN 'отменён' " +
			"WHEN 'in_progress' THEN 'в процессе' " +
			"ELSE status END",
	)
	if err != nil {
		initTx.Rollback()
		fmt.Fprintf(os.Stderr, "Критическая ошибка: %v\n", err)
		os.Exit(1)
	}
	if err := initTx.Commit(); err != nil {
		fmt.Fprintf(os.Stderr, "Критическая ошибка: %v\n", err)
		os.Exit(1)
	}

	fmt.Println("Подключение к БД coffee_shop_db выполнено успешно!")

	for {
		printMenuOptions()
		cmd := readIntInRange("Выберите пункт меню (0-15): ", 0, 15)

		switch cmd {
		case 1:
			printCustomers(db)
		case 2:
			printBaristas(db)
			printMenu(db)
		case 3:
			printOrders(db)
		case 4:
			addOrderInteractive(db)
		case 5:
			updateOrderStatusInteractive(db)
		case 6:
			query1PaidOrders(db)
		case 7:
			query2CustomersLeftJoin(db)
		case 8:
			query3OrderTotals(db)
		case 9:
			query4PopularItems(db)
		case 10:
			query5AvgPriceByCategory(db)
		case 11:
			query6ItemsAboveAvgPrice(db)
		case 12:
			query7BaristasFullJoin(db)
		case 13:
			query8RevenueByBarista(db)
		case 14:
			query9DuplicateCustomers(db)
		case 15:
			query10PeopleUnion(db)
		case 0:
			fmt.Println("Выход из программы.")
			return
		default:
			fmt.Println("Неизвестный пункт меню.")
		}
	}
}
