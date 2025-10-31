#!/bin/bash

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
BLUE='\033[0;34m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

# Matrix credentials
TOKEN=""
BASE_URL="http://localhost:8008/_matrix/client/r0"

echo -e "${BLUE}🚀 Starting Thread Testing Script${NC}"

# Step 1: Start the service
echo -e "${YELLOW}📦 Starting summarizer service...${NC}"
docker-compose -f docker-compose.summarizer.yml up -d

# Step 2: Create new room
echo -e "${YELLOW}🏠 Creating new test room...${NC}"
ROOM_RESPONSE=$(curl -s -X POST -H "Content-Type: application/json" -H "Authorization: Bearer $TOKEN" \
    -d '{"preset":"public_chat","name":"Thread Test Room - '$(date +%H:%M:%S)'"}' \
    "$BASE_URL/createRoom")

ROOM_ID=$(echo $ROOM_RESPONSE | jq -r '.room_id')
echo -e "${GREEN}✅ Created room: $ROOM_ID${NC}"

# Step 3: Invite bot
echo -e "${YELLOW}🤖 Inviting bot to room...${NC}"
curl -s -X POST -H "Content-Type: application/json" -H "Authorization: Bearer $TOKEN" \
    -d '{"user_id":"@sum_bot:nim"}' \
    "$BASE_URL/rooms/$ROOM_ID/invite" > /dev/null

sleep 2

# Step 4: Create messages and threads
echo -e "${YELLOW}📝 Creating test messages and threads...${NC}"

# Main chat message 1 (will be thread 1 root)
echo -e "${BLUE}  📨 Main chat message 1${NC}"
MSG1_RESPONSE=$(curl -s -X POST -H "Content-Type: application/json" -H "Authorization: Bearer $TOKEN" \
    -d '{"msgtype":"m.text","body":"Main chat message 1 - starting discussion about AI"}' \
    "$BASE_URL/rooms/$ROOM_ID/send/m.room.message")
THREAD1_ROOT=$(echo $MSG1_RESPONSE | jq -r '.event_id')
echo -e "${GREEN}    📍 Thread 1 root: $THREAD1_ROOT${NC}"

sleep 1

# Main chat message 2 (will be thread 2 root)
echo -e "${BLUE}  📨 Main chat message 2${NC}"
MSG2_RESPONSE=$(curl -s -X POST -H "Content-Type: application/json" -H "Authorization: Bearer $TOKEN" \
    -d '{"msgtype":"m.text","body":"Main chat message 2 - discussing blockchain technology"}' \
    "$BASE_URL/rooms/$ROOM_ID/send/m.room.message")
THREAD2_ROOT=$(echo $MSG2_RESPONSE | jq -r '.event_id')
echo -e "${GREEN}    📍 Thread 2 root: $THREAD2_ROOT${NC}"

sleep 1

# Thread 1 - Reply 1
echo -e "${BLUE}  💬 Thread 1 - Reply 1${NC}"
curl -s -X POST -H "Content-Type: application/json" -H "Authorization: Bearer $TOKEN" \
    -d '{"msgtype":"m.text","body":"Thread 1 Reply 1 - AI is fascinating topic","m.relates_to":{"rel_type":"m.thread","event_id":"'$THREAD1_ROOT'"}}' \
    "$BASE_URL/rooms/$ROOM_ID/send/m.room.message" > /dev/null

sleep 1

# Main chat message 3 (independent)
echo -e "${BLUE}  📨 Main chat message 3${NC}"
curl -s -X POST -H "Content-Type: application/json" -H "Authorization: Bearer $TOKEN" \
    -d '{"msgtype":"m.text","body":"Main chat message 3 - independent discussion about weather"}' \
    "$BASE_URL/rooms/$ROOM_ID/send/m.room.message" > /dev/null

sleep 1

# Thread 2 - Reply 1
echo -e "${BLUE}  💬 Thread 2 - Reply 1${NC}"
curl -s -X POST -H "Content-Type: application/json" -H "Authorization: Bearer $TOKEN" \
    -d '{"msgtype":"m.text","body":"Thread 2 Reply 1 - blockchain has many applications","m.relates_to":{"rel_type":"m.thread","event_id":"'$THREAD2_ROOT'"}}' \
    "$BASE_URL/rooms/$ROOM_ID/send/m.room.message" > /dev/null

sleep 1

# Thread 1 - Reply 2
echo -e "${BLUE}  💬 Thread 1 - Reply 2${NC}"
curl -s -X POST -H "Content-Type: application/json" -H "Authorization: Bearer $TOKEN" \
    -d '{"msgtype":"m.text","body":"Thread 1 Reply 2 - machine learning advances quickly","m.relates_to":{"rel_type":"m.thread","event_id":"'$THREAD1_ROOT'"}}' \
    "$BASE_URL/rooms/$ROOM_ID/send/m.room.message" > /dev/null

sleep 1

# Main chat message 4 (independent)
echo -e "${BLUE}  📨 Main chat message 4${NC}"
curl -s -X POST -H "Content-Type: application/json" -H "Authorization: Bearer $TOKEN" \
    -d '{"msgtype":"m.text","body":"Main chat message 4 - planning weekend activities"}' \
    "$BASE_URL/rooms/$ROOM_ID/send/m.room.message" > /dev/null

sleep 1

# Thread 2 - Reply 2
echo -e "${BLUE}  💬 Thread 2 - Reply 2${NC}"
curl -s -X POST -H "Content-Type: application/json" -H "Authorization: Bearer $TOKEN" \
    -d '{"msgtype":"m.text","body":"Thread 2 Reply 2 - cryptocurrency is part of blockchain","m.relates_to":{"rel_type":"m.thread","event_id":"'$THREAD2_ROOT'"}}' \
    "$BASE_URL/rooms/$ROOM_ID/send/m.room.message" > /dev/null

sleep 1

# Thread 1 - Reply 3
echo -e "${BLUE}  💬 Thread 1 - Reply 3${NC}"
curl -s -X POST -H "Content-Type: application/json" -H "Authorization: Bearer $TOKEN" \
    -d '{"msgtype":"m.text","body":"Thread 1 Reply 3 - neural networks are powerful","m.relates_to":{"rel_type":"m.thread","event_id":"'$THREAD1_ROOT'"}}' \
    "$BASE_URL/rooms/$ROOM_ID/send/m.room.message" > /dev/null

sleep 1

# Main chat message 5 (independent)
echo -e "${BLUE}  📨 Main chat message 5${NC}"
curl -s -X POST -H "Content-Type: application/json" -H "Authorization: Bearer $TOKEN" \
    -d '{"msgtype":"m.text","body":"Main chat message 5 - final independent message"}' \
    "$BASE_URL/rooms/$ROOM_ID/send/m.room.message" > /dev/null

sleep 3

echo -e "${GREEN}✅ Created test structure:${NC}"
echo -e "${YELLOW}  📊 Main chat messages: 5 (independent)${NC}"
echo -e "${YELLOW}  🧵 Thread 1: 1 root + 3 replies = 4 total${NC}"
echo -e "${YELLOW}  🧵 Thread 2: 1 root + 2 replies = 3 total${NC}"
echo -e "${YELLOW}  📋 Total messages: 10${NC}"

# Step 5: Test summarization
echo -e "${YELLOW}🧪 Testing summarization...${NC}"

# Test 1: Main chat summarization (should include ALL messages)
echo -e "${BLUE}📋 Test 1: Main chat summarization (5 messages)${NC}"
curl -s -X POST -H "Content-Type: application/json" -H "Authorization: Bearer $TOKEN" \
    -d '{"msgtype":"m.text","body":"!summarize 5 @sum_bot"}' \
    "$BASE_URL/rooms/$ROOM_ID/send/m.room.message" > /dev/null

sleep 5

echo -e "${GREEN}    ✅ Main chat test completed${NC}"

# Test 2: Thread 1 summarization (should include only thread 1 messages)
echo -e "${BLUE}🧵 Test 2: Thread 1 summarization (3 messages)${NC}"
curl -s -X POST -H "Content-Type: application/json" -H "Authorization: Bearer $TOKEN" \
    -d '{"msgtype":"m.text","body":"!summarize 3 @sum_bot","m.relates_to":{"rel_type":"m.thread","event_id":"'$THREAD1_ROOT'"}}' \
    "$BASE_URL/rooms/$ROOM_ID/send/m.room.message" > /dev/null

sleep 5

echo -e "${GREEN}    ✅ Thread 1 test completed${NC}"

# Test 3: Thread 2 summarization (should include only thread 2 messages)
echo -e "${BLUE}🧵 Test 3: Thread 2 summarization (2 messages)${NC}"
curl -s -X POST -H "Content-Type: application/json" -H "Authorization: Bearer $TOKEN" \
    -d '{"msgtype":"m.text","body":"!summarize 2 @sum_bot","m.relates_to":{"rel_type":"m.thread","event_id":"'$THREAD2_ROOT'"}}' \
    "$BASE_URL/rooms/$ROOM_ID/send/m.room.message" > /dev/null

sleep 5

echo -e "${GREEN}    ✅ Thread 2 test completed${NC}"

# Step 6: Show logs
echo -e "${YELLOW}📊 Checking logs for results...${NC}"
echo -e "${BLUE}Recent logs:${NC}"
docker-compose -f docker-compose.summarizer.yml logs --tail=20 summarizer-service | grep -E "(📊|📤|total_valid_messages|returning_count|context.*main|context.*thread)"

echo -e "${GREEN}🎉 Testing completed!${NC}"
echo -e "${YELLOW}📋 Summary:${NC}"
echo -e "  🏠 Room ID: $ROOM_ID"
echo -e "  🧵 Thread 1 Root: $THREAD1_ROOT"
echo -e "  🧵 Thread 2 Root: $THREAD2_ROOT"
echo -e "${BLUE}💡 Check logs above for detailed results${NC}"
