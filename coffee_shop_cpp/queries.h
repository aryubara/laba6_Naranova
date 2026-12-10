#ifndef QUERIES_H
#define QUERIES_H

#include <string>       
#include <pqxx/pqxx>    

using namespace std;    

int readIntInRange(const string& prompt, int minVal, int maxVal); // Чтение целого числа в заданных границах
string readNonEmptyLine(const string& prompt); // Чтение непустой строки


void printCustomers(pqxx::connection& conn); // Вывести список клиентов
void printBaristas(pqxx::connection& conn);  // Вывести список бариста
void printMenu(pqxx::connection& conn);      // Вывести меню кофейни
void printOrders(pqxx::connection& conn);    // Вывести все заказы


void addOrderInteractive(pqxx::connection& conn);          // Интерактивное добавление нового заказа
void updateOrderStatusInteractive(pqxx::connection& conn); // Интерактивное изменение статуса заказа

void query1PaidOrders(pqxx::connection& conn);         // Запрос 1: Оплаченные заказы (INNER JOIN + WHERE)
void query2CustomersLeftJoin(pqxx::connection& conn);  // Запрос 2: Все клиенты и их заказы (LEFT JOIN)
void query3OrderTotals(pqxx::connection& conn);        // Запрос 3: Итоговая сумма каждого заказа (SUM + GROUP BY)
void query4PopularItems(pqxx::connection& conn);       // Запрос 4: Популярные позиции >= 2 шт. (HAVING)
void query5AvgPriceByCategory(pqxx::connection& conn); // Запрос 5: Средняя цена по категориям (AVG + COUNT)
void query6ItemsAboveAvgPrice(pqxx::connection& conn); // Запрос 6: Позиции дороже средней цены (Подзапрос)
void query7BaristasFullJoin(pqxx::connection& conn);   // Запрос 7: Все бариста и заказы (FULL JOIN)
void query8RevenueByBarista(pqxx::connection& conn);   // Запрос 8: Выручка по бариста (CASE + COALESCE)
void query9DuplicateCustomers(pqxx::connection& conn); // Запрос 9: Поиск дубликатов клиентов (GROUP BY + HAVING)
void query10PeopleUnion(pqxx::connection& conn);       // Запрос 10: Общий список клиентов и бариста (UNION)

#endif 