"""
A small FTP server for the Macintosh on izmac's network: it lets anyone in,
with any name and password, and serves the files of a folder, read only.
Python 3, nothing to install.

    python3 ftpserver.py FOLDER [PORT]

It listens on your computer alone, on the port 2121 unless told another, and
in passive mode only: it tells the Macintosh to fetch each file from 10.0.2.2,
which is your computer as izmac's network sees it. A name with an @ in it,
which is how a client using a proxy says which server it wants, is taken as
any other.
"""

import os
import socket
import socketserver
import sys
import time

ROUTER = "10.0.2.2"


class Session(socketserver.StreamRequestHandler):
    def reply(self, line):
        print("  " + line)
        self.wfile.write((line + "\r\n").encode("latin-1"))

    def handle(self):
        self.cwd = "/"
        self.passive = None
        self.text = True
        print("A connection from %s:%s" % self.client_address)
        self.reply("220 Welcome to the FTP server of my computer.")
        while True:
            line = self.rfile.readline()
            if not line:
                break
            line = line.decode("latin-1").rstrip("\r\n")
            command, _, argument = line.partition(" ")
            command = command.upper()
            print("> " + (line if command != "PASS" else "PASS ****"))
            handler = getattr(self, "do_" + command, None)
            if handler is None:
                self.reply("502 %s is not done here." % command)
            elif handler(argument) is False:
                break
        print("Closed")

    # Where a path of the client is in the folder, kept inside it
    def local(self, path):
        path = os.path.normpath(os.path.join(self.cwd, path or "."))
        if not path.startswith("/"):
            path = "/"
        return os.path.join(FOLDER, path.lstrip("/")), path

    def do_USER(self, argument):
        self.reply("331 Any password will do.")

    def do_PASS(self, argument):
        self.reply("230 Logged in.")

    def do_SYST(self, argument):
        self.reply("215 UNIX Type: L8")

    def do_PWD(self, argument):
        self.reply('257 "%s" is the current directory.' % self.cwd)

    def do_CWD(self, argument):
        where, path = self.local(argument)
        if os.path.isdir(where):
            self.cwd = path
            self.reply("250 Now in %s." % path)
        else:
            self.reply("550 No such directory.")

    def do_CDUP(self, argument):
        self.do_CWD("..")

    # Text, A, is sent with the CR LF of FTP at the end of each line, which
    # the client turns into its own; binary, I, as it is
    def do_TYPE(self, argument):
        self.text = argument.upper().startswith("A")
        self.reply("200 Type set to %s." % argument)

    def do_MODE(self, argument):
        self.reply("200 Mode set to %s." % argument)

    def do_STRU(self, argument):
        self.reply("200 Structure set to %s." % argument)

    def do_NOOP(self, argument):
        self.reply("200 Nothing done.")

    def do_PASV(self, argument):
        if self.passive:
            self.passive.close()
        self.passive = socket.socket(socket.AF_INET, socket.SOCK_STREAM)
        self.passive.bind(("127.0.0.1", 0))
        self.passive.listen(1)
        port = self.passive.getsockname()[1]
        address = ROUTER.replace(".", ",")
        self.reply("227 Entering Passive Mode (%s,%d,%d)." % (address, port >> 8, port & 255))

    def transfer(self, data):
        if not self.passive:
            self.reply("425 Use PASV first.")
            return
        self.reply("150 Here it comes.")
        connection, _ = self.passive.accept()
        connection.sendall(data)
        connection.close()
        self.passive.close()
        self.passive = None
        self.reply("226 Done.")

    def do_LIST(self, argument):
        where, _ = self.local("" if argument.startswith("-") else argument)
        lines = []
        for name in sorted(os.listdir(where)):
            if name.startswith("."):
                continue
            info = os.stat(os.path.join(where, name))
            kind = "d" if os.path.isdir(os.path.join(where, name)) else "-"
            when = time.strftime("%b %d  %Y", time.gmtime(info.st_mtime))
            lines.append("%srw-r--r--   1 owner    group    %8d %s %s"
                         % (kind, info.st_size, when, name))
        self.transfer(("\r\n".join(lines) + "\r\n").encode("latin-1"))

    def do_NLST(self, argument):
        where, _ = self.local("" if argument.startswith("-") else argument)
        names = [n for n in sorted(os.listdir(where)) if not n.startswith(".")]
        self.transfer(("\r\n".join(names) + "\r\n").encode("latin-1"))

    def do_RETR(self, argument):
        where, _ = self.local(argument)
        if not os.path.isfile(where):
            self.reply("550 No such file.")
            return
        with open(where, "rb") as file:
            data = file.read()
        if self.text:
            data = data.replace(b"\r\n", b"\n").replace(b"\n", b"\r\n")
        self.transfer(data)

    def do_QUIT(self, argument):
        self.reply("221 Goodbye.")
        return False


class Server(socketserver.ThreadingTCPServer):
    allow_reuse_address = True
    daemon_threads = True


if __name__ == "__main__":
    FOLDER = os.path.abspath(sys.argv[1] if len(sys.argv) > 1 else ".")
    PORT = int(sys.argv[2]) if len(sys.argv) > 2 else 2121
    sys.stdout.reconfigure(line_buffering=True)
    print("Serving %s on the port %d" % (FOLDER, PORT))
    with Server(("127.0.0.1", PORT), Session) as server:
        server.serve_forever()
