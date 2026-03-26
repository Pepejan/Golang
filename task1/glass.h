#ifndef GLASS_H
#define GLASS_H

double pricePerSqCm(const char* material, int chambers);
double calcGlass(double width, double height, const char* material, int chambers);
double calcTotal(double glassPrice, int windowsill);

#endif