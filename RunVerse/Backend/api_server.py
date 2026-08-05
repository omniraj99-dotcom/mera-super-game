import http.server
import socketserver
import json
import os

PORT = 8080
DIRECTORY = "../Build" # Serve files from the Build directory

class MockAPIHandler(http.server.SimpleHTTPRequestHandler):
    def __init__(self, *args, **kwargs):
        # Ensure it serves from the correct directory relative to where the script is run
        super().__init__(*args, directory=DIRECTORY, **kwargs)

    def do_GET(self):
        if self.path == '/api/auth':
            self.send_response(200)
            self.send_header('Content-type', 'application/json')
            self.end_headers()
            response = {
                "status": "success",
                "user": {
                    "id": "u_12345",
                    "username": "RunnerOne",
                    "level": 15
                }
            }
            self.wfile.write(json.dumps(response).encode('utf-8'))
            return

        if self.path == '/api/profile':
            self.send_response(200)
            self.send_header('Content-type', 'application/json')
            self.end_headers()
            response = {
                "status": "success",
                "stats": {
                    "high_score": 14500,
                    "games_played": 120,
                    "coins": 450
                }
            }
            self.wfile.write(json.dumps(response).encode('utf-8'))
            return

        # Fallback to default serving for static files (html, css, js)
        return http.server.SimpleHTTPRequestHandler.do_GET(self)

if __name__ == "__main__":
    # Change working directory so relative paths work properly
    os.chdir(os.path.dirname(os.path.abspath(__file__)))

    Handler = MockAPIHandler
    with socketserver.TCPServer(("", PORT), Handler) as httpd:
        print(f"Serving at port {PORT}")
        httpd.serve_forever()
