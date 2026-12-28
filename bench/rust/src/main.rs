// The same calls as speed.bx, with wiremock and mockito: both are real servers.
use std::time::{Duration, Instant};
use wiremock::{matchers::{method, path}, Mock, MockServer, ResponseTemplate};

macro_rules! measure {
    ($who:expr, $name:expr, $times:expr, $work:expr) => {{
        let mut best = Duration::MAX;
        for _ in 0..10 {
            let start = Instant::now();
            for _ in 0..$times { $work; }
            best = best.min(start.elapsed());
        }
        println!("{}\t{}\t{}", $who, $name, best.as_nanos() / $times);
    }};
}

#[tokio::main]
async fn main() {
    let client = reqwest::Client::new();
    let server = MockServer::start().await;
    Mock::given(method("GET")).and(path("/orders")).respond_with(ResponseTemplate::new(200).set_body_string("ok")).mount(&server).await;
    let url = format!("{}/orders", server.uri());
    measure!("wiremock", "A call to a real server", 300,
        assert_eq!(client.get(&url).send().await.unwrap().text().await.unwrap(), "ok"));

    let mut server = mockito::Server::new_async().await;
    let _m = server.mock("GET", "/orders").with_body("ok").expect_at_least(1).create_async().await;
    let url = format!("{}/orders", server.url());
    measure!("mockito", "A call to a real server", 300,
        assert_eq!(client.get(&url).send().await.unwrap().text().await.unwrap(), "ok"));
}
