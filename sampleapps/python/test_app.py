import os
import unittest
from unittest.mock import patch

from app import app, cpu_work, listen_address


class SampleAppTest(unittest.TestCase):
    def setUp(self):
        app.config.update(TESTING=True)
        self.client = app.test_client()

    def test_routes(self):
        self.assertEqual(self.client.get("/").status_code, 200)
        self.assertEqual(self.client.get("/healthz").status_code, 204)
        self.assertEqual(self.client.get("/error").status_code, 500)

    def test_work(self):
        response = self.client.get("/work?iterations=10&fanout=false&error=false")
        self.assertEqual(response.status_code, 200)
        self.assertEqual(response.json["iterations"], 10)
        self.assertEqual(len(response.json["stages"]), 5)
        self.assertTrue(response.json["orderId"].startswith("ord-"))

        failure = self.client.get("/work?iterations=10&fanout=false&error=true")
        self.assertEqual(failure.status_code, 500)
        self.assertGreaterEqual(failure.json["completedStages"], 3)

    def test_sample_address(self):
        with patch.dict(os.environ, {"SAMPLE_ADDR": "127.0.0.1:8081"}):
            self.assertEqual(listen_address(), ("127.0.0.1", 8081))


if __name__ == "__main__":
    unittest.main()
