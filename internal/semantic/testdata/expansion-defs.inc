#define UNIT 2
#define VALUE UNIT
#define ADD(%0,%1) ((%0)+(%1))
#define SCALE(%0) ADD(%0, VALUE)
#define AGAIN(%0) SCALE(%0)
