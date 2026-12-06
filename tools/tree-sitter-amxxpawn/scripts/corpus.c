#include <tree_sitter/api.h>
#include <stdio.h>
#include <stdint.h>
#include <stdlib.h>
#include <string.h>
extern const TSLanguage *tree_sitter_amxxpawn(void);
static void scan(TSNode n, unsigned *errors, unsigned *missing, unsigned *pos, unsigned *end) {
  if (!strcmp(ts_node_type(n), "ERROR")) {
    if (*errors == 0) { *pos=ts_node_start_point(n).row+1; *end=ts_node_start_point(n).column+1; }
    ++*errors;
  }
  if (ts_node_is_missing(n)) ++*missing;
  for (uint32_t i=0;i<ts_node_child_count(n);++i) scan(ts_node_child(n,i),errors,missing,pos,end);
}
int main(int argc, char **argv) {
  TSParser *parser=ts_parser_new();
  if (!ts_parser_set_language(parser,tree_sitter_amxxpawn())) return 2;
  for(int a=1;a<argc;++a){
    FILE *f=fopen(argv[a],"rb");if(!f)return 3;fseek(f,0,SEEK_END);long size=ftell(f);rewind(f);
    if(size<0||size>4*1024*1024)return 4;
    char *buf=malloc((size_t)size+1);if(fread(buf,1,size,f)!=(size_t)size)return 5;fclose(f);
    TSTree *t=ts_parser_parse_string(parser,NULL,buf,(uint32_t)size);TSNode root=ts_tree_root_node(t);
    unsigned errors=0,missing=0,pos=0,col=0;scan(root,&errors,&missing,&pos,&col);
    printf("%u\t%u\t%u:%u\t%s\n",errors,missing,pos,col,argv[a]);
    if (getenv("DUMP_TREE")) { char *out=ts_node_string(root); puts(out); free(out); }
    ts_tree_delete(t);free(buf);
  }
  ts_parser_delete(parser);return 0;
}
