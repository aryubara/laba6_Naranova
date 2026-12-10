#ifndef DB_H
#define DB_H

#include <string>      
#include <pqxx/pqxx>    // Подключаем библиотеку libpqxx для работы с PostgreSQL

using namespace std;    
pqxx::connection connectToDb(const string& connStr);

#endif 