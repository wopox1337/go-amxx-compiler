#pragma semicolon 1
#define LIMIT 20
#define DOUBLE(%1, %2) ((%1) + (%2))
#if defined LIMIT
new branch_value = LIMIT;
#else
new branch_value = 10;
#endif
new before = branch_value;
new calc = DOUBLE(1, 2);
#undef LIMIT
new after = LIMIT;
#tryinclude <colors>
new color = GREEN;
#tryinclude <missing>
new missing = NOT_KNOWN;
