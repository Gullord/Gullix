#!/bin/sh

KREL=$(uname -r)
MODULE_DIR="/lib/modules/$KREL"

case "$1" in
        start)
                if [ ! -d "$MODULE_DIR" ]; then
                        echo "WiFi driver: missing module directory $MODULE_DIR"
                        exit 0
                fi

                depmod -a "$KREL" 2>/dev/null || true
                if modprobe r8723bs 2>/tmp/r8723bs-load.err; then
                        sleep 1
                        echo "WiFi driver: r8723bs loaded"
                else
                        echo "WiFi driver: r8723bs failed to load"
                        cat /tmp/r8723bs-load.err 2>/dev/null || true
                fi
                ;;
        stop)
                modprobe -r r8723bs 2>/dev/null || true
                ;;
        restart)
                "$0" stop
                "$0" start
                ;;
        *)
                echo "Usage: $0 {start|stop|restart}"
                exit 1
                ;;
esac
