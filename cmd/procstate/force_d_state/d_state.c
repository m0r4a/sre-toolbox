#include <stdio.h>
#include <stdlib.h>
#include <unistd.h>
#include <sys/types.h>

int main() {
    printf("Parent PID (will enter D state): %d\n", getpid());

    pid_t pid = vfork();

    if (pid < 0) {
        perror("vfork error");
        exit(1);
    } else if (pid == 0) {
        sleep(300);
        _exit(0);
    } else {
        printf("Parent process exited D state.\n");
    }

    return 0;
}
