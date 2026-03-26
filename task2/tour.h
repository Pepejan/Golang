#ifndef TOUR_H
#define TOUR_H

double pricePerDay(const char* country, const char* season);
double calcTour(const char* country, const char* season, int days, int tickets, int guide, int luxury);

#endif