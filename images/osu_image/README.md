# Test with libfabric monitoring

```bash 
/usr/local/bin/mpirun \
        --mca plm_ssh_args "-p 9922" \
        -x FI_HOOK="ofi_hook_monitor" \
        -x FI_LOG_LEVEL="debug" \
        -x FI_PROVIDER_PATH=/usr/local/lib64/libfabric/ \
        --mca mtl ofi --mca pml cm \
        --mca mtl_ofi_provider_include "sockets,tcp,udp" \
        --host localhost,10.21.0.49 /home/mpiuser/osu/libexec/osu-micro-benchmarks/mpi/pt2pt/osu_bw 
```
By default, OpenMPI 5 blacklists tcp and udp, so whitelist them