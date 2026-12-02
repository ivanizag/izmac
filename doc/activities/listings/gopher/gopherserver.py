"""
A small Gopher server for the Macintosh on izmac's network: it serves a
folder, its folders as menus and its files as documents of text. Python 3,
nothing to install.

    python3 gopherserver.py FOLDER [PORT]

It listens on your computer alone, on the port 7070 unless told another, and
gives the Macintosh 10.0.2.2 as the address of every item, which is your
computer as izmac's network sees it.
"""

import os
import socketserver
import sys

ROUTER = "10.0.2.2"


class Session(socketserver.StreamRequestHandler):
    def handle(self):
        selector = self.rfile.readline().decode("latin-1").rstrip("\r\n")
        print("Asked for %r" % (selector or "/"))
        path = os.path.normpath("/" + selector.split("\t")[0]).lstrip("/")
        where = os.path.join(FOLDER, path)
        if os.path.isdir(where):
            self.wfile.write(menu(where, path))
        elif os.path.isfile(where):
            with open(where, "rb") as file:
                text = file.read().replace(b"\r\n", b"\n").replace(b"\n", b"\r\n")
            self.wfile.write(text + b".\r\n")
        else:
            self.wfile.write(b"3Nothing is there\t\terror.host\t1\r\n.\r\n")


def menu(where, path):
    """A menu of a folder: its folders and files in the order of their names,
    the files without their .txt"""
    lines = []
    for name in sorted(os.listdir(where)):
        if name.startswith("."):
            continue
        folder = os.path.isdir(os.path.join(where, name))
        shown = name[:-4] if name.endswith(".txt") and not folder else name
        selector = "/" + "/".join(filter(None, [path, name]))
        lines.append("%s%s\t%s\t%s\t%d" % ("1" if folder else "0", shown, selector, ROUTER, PORT))
    return ("\r\n".join(lines) + "\r\n.\r\n").encode("latin-1")


class Server(socketserver.ThreadingTCPServer):
    allow_reuse_address = True
    daemon_threads = True


if __name__ == "__main__":
    FOLDER = os.path.abspath(sys.argv[1] if len(sys.argv) > 1 else ".")
    PORT = int(sys.argv[2]) if len(sys.argv) > 2 else 7070
    sys.stdout.reconfigure(line_buffering=True)
    print("Serving %s on the port %d" % (FOLDER, PORT))
    with Server(("127.0.0.1", PORT), Session) as server:
        server.serve_forever()
