#include "db.h"        
#include <stdexcept>    

using namespace std;    


pqxx::connection connectToDb(const string& connStr) {
    
    pqxx::connection conn(connStr); 

    if (!conn.is_open()) {
        
        throw runtime_error("Не удалось открыть подключение к PostgreSQL");
    }
    return conn;
}
