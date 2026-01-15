

from locust import HttpUser, task, between

class MyUser(HttpUser):
    wait_time = between(1, 3)

    @task
    def post_example(self):
        self.client.post("/api/message", json={"description": "una descripcion xd", "country": "Peru","weather":"soleado"})
