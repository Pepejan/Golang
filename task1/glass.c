#include <string.h>
#include "glass.h"

// pricePerSqCm повертає ціну за 1 см² склопакета
double pricePerSqCm(const char* material, int chambers) {
    if (strcmp(material, "wood") == 0)      return chambers == 1 ? 2.5 : 3.0;
    if (strcmp(material, "metal") == 0)     return chambers == 1 ? 0.5 : 1.0;
    if (strcmp(material, "metalplas") == 0) return chambers == 1 ? 1.5 : 2.0;
    return 0.0;
}

// calcGlass обчислює вартість склопакета (площа в см²)
double calcGlass(double width, double height, const char* material, int chambers) {
    double area = width * height / 100.0;
    return area * pricePerSqCm(material, chambers);
}

// calcTotal додає вартість підвіконня якщо потрібно
double calcTotal(double glassPrice, int windowsill) {
    return windowsill ? glassPrice + 350.0 : glassPrice;
}