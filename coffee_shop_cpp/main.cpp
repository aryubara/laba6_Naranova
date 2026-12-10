#include <iostream>
#include <string>
#include "db.h"
#include "queries.h"

using namespace std;

static void printMenuOptions() {
    cout << "\n========== КОФЕЙНЯ: МЕНЮ ==========\n"
         << "--- Действия с программой ---\n"
         << "1.  Показать клиентов\n"
         << "2.  Показать бариста и меню\n"
         << "3.  Показать все заказы\n"
         << "4.  Добавить новый заказ\n"
         << "5.  Изменить статус заказа\n"
         << "--- Аналитические запросы к БД ---\n"
         << "6.  [Запрос 1]  Оплаченные заказы (JOIN + WHERE)\n"
         << "7.  [Запрос 2]  Клиенты и их заказы (LEFT JOIN)\n"
         << "8.  [Запрос 3]  Сумма по каждому заказу (SUM + GROUP BY)\n"
         << "9.  [Запрос 4]  Популярные позиции >= 2 шт. (HAVING)\n"
         << "10. [Запрос 5]  Средняя цена по категориям (AVG + COUNT)\n"
         << "11. [Запрос 6]  Позиции дороже средней цены (Подзапрос)\n"
         << "12. [Запрос 7]  Бариста и заказы (FULL JOIN)\n"
         << "13. [Запрос 8]  Выручка по бариста (CASE + COALESCE)\n"
         << "14. [Запрос 9]  Поиск дубликатов клиентов (HAVING COUNT > 1)\n"
         << "15. [Запрос 10] Общий список клиентов и бариста (UNION)\n"
         << "-----------------------------------\n"
         << "0.  Выход\n"
         << "===================================\n";
}

int main() {
    setlocale(LC_ALL, "Russian");

    string connStr = "host=localhost port=5432 dbname=coffee_shop_db user=postgres password=postgres";

    try {
        pqxx::connection conn = connectToDb(connStr);
        pqxx::work initTxn(conn);
        initTxn.exec(
            "UPDATE orders SET status = CASE status "
            "WHEN 'paid' THEN 'оплачен' "
            "WHEN 'cancelled' THEN 'отменён' "
            "WHEN 'in_progress' THEN 'в процессе' "
            "ELSE status END"
        );
        initTxn.commit();
        cout << "Подключение к БД coffee_shop_db выполнено успешно!\n";

        while (true) {
            printMenuOptions();
            int cmd = readIntInRange("Выберите пункт меню (0-15): ", 0, 15);

            switch (cmd) {
                case 1:
                    printCustomers(conn);
                    break;
                case 2:
                    printBaristas(conn);
                    printMenu(conn);
                    break;
                case 3:
                    printOrders(conn);
                    break;
                case 4:
                    addOrderInteractive(conn);
                    break;
                case 5:
                    updateOrderStatusInteractive(conn);
                    break;
                case 6:
                    query1PaidOrders(conn);
                    break;
                case 7:
                    query2CustomersLeftJoin(conn);
                    break;
                case 8:
                    query3OrderTotals(conn);
                    break;
                case 9:
                    query4PopularItems(conn);
                    break;
                case 10:
                    query5AvgPriceByCategory(conn);
                    break;
                case 11:
                    query6ItemsAboveAvgPrice(conn);
                    break;
                case 12:
                    query7BaristasFullJoin(conn);
                    break;
                case 13:
                    query8RevenueByBarista(conn);
                    break;
                case 14:
                    query9DuplicateCustomers(conn);
                    break;
                case 15:
                    query10PeopleUnion(conn);
                    break;
                case 0:
                    cout << "Выход из программы.\n";
                    return 0;
                default:
                    cout << "Неизвестный пункт меню.\n";
                    break;
            }
        }
    } catch (const exception& e) {
        cerr << "Критическая ошибка: " << e.what() << endl;
        return 1;
    }
}