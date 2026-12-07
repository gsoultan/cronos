"""
A mail server that keeps what it is sent, for the live scripts.

Accepts anything on localhost, writes each message to the directory given as
the second argument, and answers nothing else. Enough of SMTP for a client that
sends one message per connection with no TLS and no authentication: which is
what cronos does against a relay on localhost.

    python3 scripts/smtp-sink.py 2526 /tmp/mail
"""
import os
import socketserver
import sys
import time

PORT, OUT = int(sys.argv[1]), sys.argv[2]
os.makedirs(OUT, exist_ok=True)


class Session(socketserver.StreamRequestHandler):
    def say(self, line):
        self.wfile.write((line + "\r\n").encode())

    def handle(self):
        self.say("220 sink ready")
        while True:
            raw = self.rfile.readline()
            if not raw:
                return
            verb = raw.decode(errors="replace").strip().split(" ")[0].upper()
            if verb in ("EHLO", "HELO"):
                self.say("250 sink")
            elif verb in ("MAIL", "RCPT", "RSET", "NOOP"):
                self.say("250 ok")
            elif verb == "DATA":
                self.say("354 go ahead")
                body = []
                while True:
                    line = self.rfile.readline()
                    if not line or line in (b".\r\n", b".\n"):
                        break
                    body.append(line)
                name = os.path.join(OUT, f"{time.time_ns()}.eml")
                with open(name, "wb") as f:
                    f.writelines(body)
                self.say("250 kept")
            elif verb == "QUIT":
                self.say("221 bye")
                return
            else:
                self.say("502 not here")


socketserver.ThreadingTCPServer.allow_reuse_address = True
with socketserver.ThreadingTCPServer(("127.0.0.1", PORT), Session) as server:
    server.serve_forever()
