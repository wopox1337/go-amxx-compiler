public optimizer_source_origin(mode)
{
    if (mode)
    {
#if defined ADD_RELOAD
        #include "vm_optimizer_raw_reload.inc"
#endif
        return 7;
    }
    return 3;
}
