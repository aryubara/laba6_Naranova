#include "queries.h"
#include <iostream>
#include <limits>
#include <sstream>

using namespace std;

// Защита от дурака: читаем целое число в диапазоне [minVal; maxVal]
int readIntInRange(const string& prompt, int minVal, int maxVal) {
    while (true) {
        cout << prompt;
        string line;
         // Считываем всю введённую строку целиком; если произошёл сбой потока, сбрасываем его
        if (!getline(cin, line)) {
            cin.clear();
            continue;
        }

        stringstream ss(line); // Помещаем строку в строковый поток для разбора
        int value = 0;
        char extra = '\0';
        if (!(ss >> value) || (ss >> extra)) {
            cout << "Ошибка: нужно ввести целое число (например, " << minVal << "). Попробуйте снова.\n";
            continue;
        }

        if (value < minVal || value > maxVal) {
            cout << "Ошибка: число должно быть от " << minVal << " до " << maxVal << ". Попробуйте снова.\n";
            continue;
        }

        return value;
    }
}

// Защита от дурака: не пустая строка
string readNonEmptyLine(const string& prompt) {
    while (true) {
        cout << prompt;
        string line;
        if (!getline(cin, line)) {
            cin.clear();
            continue;
        }
        //проверка каждого символа строки
        bool hasNonSpace = false;
        for (unsigned char ch : line) {
            if (!isspace(ch)) {
                hasNonSpace = true;
                break;
            }
        }

        if (!hasNonSpace) {
            cout << "Ошибка: строка не может быть пустой. Попробуйте снова.\n";
            continue;
        }

        return line;
    }
}

void printCustomers(pqxx::connection& conn) {
    pqxx::nontransaction ntxn(conn);
    pqxx::result res = ntxn.exec("SELECT customer_id, full_name, phone, bonus_points FROM customers ORDER BY customer_id");
    cout << "\n--- Клиенты ---\n";
    for (const auto& r : res) {
        cout << "[" << r["customer_id"].c_str() << "] "
             << r["full_name"].c_str() << " | тел: " << r["phone"].c_str()
             << " | бонусы: " << r["bonus_points"].c_str() << "\n";
    }
}

void printBaristas(pqxx::connection& conn) {
    pqxx::nontransaction ntxn(conn);
    pqxx::result res = ntxn.exec("SELECT barista_id, full_name, shift_role FROM baristas ORDER BY barista_id");
    cout << "\n--- Бариста ---\n";
    for (const auto& r : res) {
        cout << "[" << r["barista_id"].c_str() << "] "
             << r["full_name"].c_str() << " (" << r["shift_role"].c_str() << ")\n";
    }
}

void printMenu(pqxx::connection& conn) {
    pqxx::nontransaction ntxn(conn);
    pqxx::result res = ntxn.exec("SELECT item_id, title, category, price FROM menu_items ORDER BY item_id");
    cout << "\n--- Меню ---\n";
    for (const auto& r : res) {
        cout << "[" << r["item_id"].c_str() << "] "
             << r["title"].c_str() << " (" << r["category"].c_str() << ") — "
             << r["price"].c_str() << " руб.\n";
    }
}

void printOrders(pqxx::connection& conn) {
    pqxx::nontransaction ntxn(conn);
    pqxx::result res = ntxn.exec(
        "SELECT o.order_id, c.full_name AS customer, b.full_name AS barista, o.status "
        "FROM orders o "
        "JOIN customers c ON o.customer_id = c.customer_id "
        "JOIN baristas b ON o.barista_id = b.barista_id "
        "ORDER BY o.order_id"
    );
    cout << "\n--- Заказы ---\n";
    for (const auto& r : res) {
        cout << "Заказ #" << r["order_id"].c_str()
             << " | клиент: " << r["customer"].c_str()
             << " | бариста: " << r["barista"].c_str()
             << " | статус: " << r["status"].c_str() << "\n";
    }
}
//создание нового закзаза
void addOrderInteractive(pqxx::connection& conn) {
    printCustomers(conn);
    int customerId = readIntInRange("Введите ID клиента: ", 1, 1000000);

    printBaristas(conn);
    int baristaId = readIntInRange("Введите ID бариста: ", 1, 1000000);

    printMenu(conn);
    int itemId = readIntInRange("Введите ID позиции меню: ", 1, 1000000);
    int quantity = readIntInRange("Введите количество (1..100): ", 1, 100);

    try {
        pqxx::work txn(conn);

        pqxx::result cCheck = txn.exec_params("SELECT 1 FROM customers WHERE customer_id = $1", customerId);
        if (cCheck.empty()) {
            cout << "Ошибка: клиента с ID " << customerId << " не существует. Заказ отменён.\n";
            return;
        }

        pqxx::result bCheck = txn.exec_params("SELECT 1 FROM baristas WHERE barista_id = $1", baristaId);
        if (bCheck.empty()) {
            cout << "Ошибка: бариста с ID " << baristaId << " не существует. Заказ отменён.\n";
            return;
        }

        pqxx::result mCheck = txn.exec_params("SELECT 1 FROM menu_items WHERE item_id = $1", itemId);
        if (mCheck.empty()) {
            cout << "Ошибка: позиции меню с ID " << itemId << " не существует. Заказ отменён.\n";
            return;
        }
        
        pqxx::result res = txn.exec_params(
            "INSERT INTO orders (customer_id, barista_id, status) "
            "VALUES ($1, $2, 'оплачен') RETURNING order_id",
            customerId, baristaId
        );
        //первая сртрока первый столбец и превращаем в целое число
        int orderId = res[0][0].as<int>();

        txn.exec_params(
            "INSERT INTO order_items (order_id, item_id, quantity) "
            "VALUES ($1, $2, $3)",
            orderId, itemId, quantity
        );

        txn.commit();
        cout << "Успешно создан заказ #" << orderId << "!\n";
    } catch (const exception& e) {
        cout << "Ошибка при добавлении заказа: " << e.what() << "\n";
    }
}
//изменить статутс
void updateOrderStatusInteractive(pqxx::connection& conn) {
    printOrders(conn);
    int orderId = readIntInRange("Введите ID заказа для смены статуса: ", 1, 1000000);

    cout << "Выберите новый статус:\n"
         << "1 - оплачен\n"
         << "2 - отменён\n"
         << "3 - в процессе\n";
    int choice = readIntInRange("Ваш выбор (1-3): ", 1, 3);

    string newStatus = "оплачен";
    if (choice == 2) newStatus = "отменён";
    else if (choice == 3) newStatus = "в процессе";

    try {
        pqxx::work txn(conn);
        pqxx::result res = txn.exec_params(
            "UPDATE orders SET status = $1 WHERE order_id = $2 RETURNING order_id",
            newStatus, orderId
        );
        if (res.empty()) {
            cout << "Ошибка: заказ #" << orderId << " не найден.\n";
            return;
        }
        txn.commit();
        cout << "Статус заказа #" << orderId << " изменён на '" << newStatus << "'.\n";
    } catch (const exception& e) {
        cout << "Ошибка при обновлении статуса: " << e.what() << "\n";
    }
}
// Запрос 1: Внутреннее соединение (JOIN) с фильтрацией по статусу (WHERE)
void query1PaidOrders(pqxx::connection& conn) {
    pqxx::nontransaction ntxn(conn);
    cout << "\n--- Запрос 1. Оплаченные заказы (INNER JOIN + WHERE) ---\n";
    pqxx::result res = ntxn.exec(
        "SELECT o.order_id, c.full_name AS customer, b.full_name AS barista "
        "FROM orders o "
        "JOIN customers c ON o.customer_id = c.customer_id "
        "JOIN baristas b ON o.barista_id = b.barista_id "
        "WHERE o.status = 'оплачен' ORDER BY o.order_id"
    );
    for (const auto& row : res) {
        cout << "Заказ #" << row["order_id"].c_str()
             << " | клиент: " << row["customer"].c_str()
             << " | бариста: " << row["barista"].c_str() << "\n";
    }
}
// Запрос 2: Левое внешнее соединение (LEFT JOIN) — выводит всех клиентов, даже без заказов
void query2CustomersLeftJoin(pqxx::connection& conn) {
    pqxx::nontransaction ntxn(conn);
    cout << "\n--- Запрос 2. Клиенты и их заказы (LEFT JOIN) ---\n";
    pqxx::result res = ntxn.exec(
        "SELECT c.full_name, o.order_id "
        "FROM customers c "
        "LEFT JOIN orders o ON c.customer_id = o.customer_id "
        "ORDER BY c.customer_id"
    );
    for (const auto& row : res) {
        cout << row["full_name"].c_str() << " -> заказ: "
             << (row["order_id"].is_null() ? "нет" : row["order_id"].c_str()) << "\n";
    }
}
// Запрос 3: Подсчёт итоговой стоимости каждого заказа (SUM + GROUP BY)
void query3OrderTotals(pqxx::connection& conn) {
    pqxx::nontransaction ntxn(conn);
    cout << "\n--- Запрос 3. Сумма по каждому заказу (SUM + GROUP BY) ---\n";
    pqxx::result res = ntxn.exec(
        "SELECT oi.order_id, SUM(m.price * oi.quantity) AS total_amount "
        "FROM order_items oi "
        "JOIN menu_items m ON oi.item_id = m.item_id "
        "GROUP BY oi.order_id ORDER BY oi.order_id"
    );
    for (const auto& row : res) {
        cout << "Заказ #" << row["order_id"].c_str()
             << " | сумма: " << row["total_amount"].c_str() << " руб.\n";
    }
}
// Запрос 4: Фильтрация сгруппированных данных через HAVING (продано >= 2 шт.)
void query4PopularItems(pqxx::connection& conn) {
    pqxx::nontransaction ntxn(conn);
    cout << "\n--- Запрос 4. Популярные позиции, продано >= 2 шт. (HAVING) ---\n";
    pqxx::result res = ntxn.exec(
        "SELECT m.title, SUM(oi.quantity) AS total_qty "
        "FROM order_items oi "
        "JOIN menu_items m ON oi.item_id = m.item_id "
        "GROUP BY m.title HAVING SUM(oi.quantity) >= 2 ORDER BY total_qty DESC"
    );
    for (const auto& row : res) {
        cout << row["title"].c_str() << " — " << row["total_qty"].c_str() << " шт.\n";
    }
}
// Запрос 5: Агрегатные функции AVG (среднее с округлением) и COUNT (количество) по категориям
void query5AvgPriceByCategory(pqxx::connection& conn) {
    pqxx::nontransaction ntxn(conn);
    cout << "\n--- Запрос 5. Средняя цена по категориям (AVG + COUNT) ---\n";
    pqxx::result res = ntxn.exec(
        "SELECT category, ROUND(AVG(price), 2) AS avg_price, COUNT(*) AS cnt "
        "FROM menu_items GROUP BY category ORDER BY category"
    );
    for (const auto& row : res) {
        cout << row["category"].c_str() << " | ср. цена: " << row["avg_price"].c_str()
             << " | позиций: " << row["cnt"].c_str() << "\n";
    }
}
// Запрос 6: Использование вложенного подзапроса в условии WHERE
void query6ItemsAboveAvgPrice(pqxx::connection& conn) {
    pqxx::nontransaction ntxn(conn);
    cout << "\n--- Запрос 6. Позиции дороже средней цены (Подзапрос) ---\n";
    pqxx::result res = ntxn.exec(
        "SELECT title, price FROM menu_items "
        "WHERE price > (SELECT AVG(price) FROM menu_items) ORDER BY price DESC"
    );
    for (const auto& row : res) {
        cout << row["title"].c_str() << " — " << row["price"].c_str() << " руб.\n";
    }
}
// Запрос 7: Полное внешнее соединение (FULL JOIN) бариста и заказов
void query7BaristasFullJoin(pqxx::connection& conn) {
    pqxx::nontransaction ntxn(conn);
    cout << "\n--- Запрос 7. Бариста и заказы (FULL JOIN) ---\n";
    pqxx::result res = ntxn.exec(
        "SELECT b.full_name AS barista, o.order_id "
        "FROM baristas b FULL JOIN orders o ON b.barista_id = o.barista_id "
        "ORDER BY b.barista_id NULLS LAST, o.order_id"
    );
    for (const auto& row : res) {
        cout << "Бариста: " << (row["barista"].is_null() ? "не указан" : row["barista"].c_str())
             << " | заказ: " << (row["order_id"].is_null() ? "нет" : row["order_id"].c_str()) << "\n";
    }
}
// Запрос 8: Выручка бариста только по оплаченным заказам (CASE) с заменой NULL на 0 (COALESCE)
void query8RevenueByBarista(pqxx::connection& conn) {
    pqxx::nontransaction ntxn(conn);
    cout << "\n--- Запрос 8. Выручка по бариста (LEFT JOIN + CASE + COALESCE) ---\n";
    pqxx::result res = ntxn.exec(
        "SELECT b.full_name, "
        "COALESCE(SUM(CASE WHEN o.status = 'оплачен' THEN m.price * oi.quantity ELSE 0 END), 0) AS revenue "
        "FROM baristas b "
        "LEFT JOIN orders o ON b.barista_id = o.barista_id "
        "LEFT JOIN order_items oi ON o.order_id = oi.order_id "
        "LEFT JOIN menu_items m ON oi.item_id = m.item_id "
        "GROUP BY b.barista_id, b.full_name ORDER BY revenue DESC"
    );
    for (const auto& row : res) {
        cout << row["full_name"].c_str() << " | выручка: " << row["revenue"].c_str() << " руб.\n";
    }
}
// Запрос 9: Поиск повторяющихся имён клиентов через GROUP BY и HAVING COUNT() > 1
void query9DuplicateCustomers(pqxx::connection& conn) {
    pqxx::nontransaction ntxn(conn);
    cout << "\n--- Запрос 9. Проверка дубликатов имён клиентов (GROUP BY + HAVING) ---\n";
    pqxx::result res = ntxn.exec(
        "SELECT full_name, COUNT(*) AS cnt FROM customers GROUP BY full_name HAVING COUNT(*) > 1"
    );
    if (res.empty()) {
        cout << "Дубликатов имён клиентов не найдено.\n";
    } else {
        for (const auto& row : res) {
            cout << "Дубликат: " << row["full_name"].c_str() << " (" << row["cnt"].c_str() << ")\n";
        }
    }
}
// Запрос 10: Объединение двух выборок (клиентов и бариста) в один список через UNION
void query10PeopleUnion(pqxx::connection& conn) {
    pqxx::nontransaction ntxn(conn);
    cout << "\n--- Запрос 10. Объединённый список клиентов и бариста (UNION) ---\n";
    pqxx::result res = ntxn.exec(
        "SELECT full_name, 'Клиент' AS role FROM customers "
        "UNION "
        "SELECT full_name, 'Бариста' AS role FROM baristas "
        "ORDER BY full_name"
    );
    for (const auto& row : res) {
        cout << row["full_name"].c_str() << " (" << row["role"].c_str() << ")\n";
    }
}