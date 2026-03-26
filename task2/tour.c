#include <string.h>
#include "tour.h"

// pricePerDay повертає ціну за 1 день подорожі
double pricePerDay(const char* country, const char* season) {
    if (strcmp(country, "bulgaria") == 0 && strcmp(season, "summer") == 0) return 100.0;
    if (strcmp(country, "bulgaria") == 0 && strcmp(season, "winter") == 0) return 150.0;
    if (strcmp(country, "germany") == 0  && strcmp(season, "summer") == 0) return 160.0;
    if (strcmp(country, "germany") == 0  && strcmp(season, "winter") == 0) return 200.0;
    if (strcmp(country, "poland") == 0   && strcmp(season, "summer") == 0) return 120.0;
    if (strcmp(country, "poland") == 0   && strcmp(season, "winter") == 0) return 180.0;
    return 0.0;
}

// calcTour обчислює загальну вартість туру
// tickets — кількість путівок, guide — чи потрібен гід, luxury — номер люкс
double calcTour(const char* country, const char* season, int days, int tickets, int guide, int luxury) {
    double base = pricePerDay(country, season) * days * tickets;
    double guideCost = guide ? 50.0 * days * tickets : 0.0;
    double luxuryCost = luxury ? base * 0.20 : 0.0;
    return base + guideCost + luxuryCost;
}