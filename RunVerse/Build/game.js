const canvas = document.getElementById('gameCanvas');
const ctx = canvas.getContext('2d');

// UI Elements
const mainMenu = document.getElementById('main-menu');
const gameUI = document.getElementById('game-ui');
const gameOverMenu = document.getElementById('game-over');
const scoreDisplay = document.getElementById('score-display');
const finalScore = document.getElementById('final-score');
const startBtn = document.getElementById('start-btn');
const restartBtn = document.getElementById('restart-btn');
const menuBtn = document.getElementById('menu-btn');
const authStatus = document.getElementById('auth-status');

// Game Settings
let canvasWidth = window.innerWidth;
let canvasHeight = window.innerHeight;
canvas.width = canvasWidth;
canvas.height = canvasHeight;

window.addEventListener('resize', () => {
    canvasWidth = window.innerWidth;
    canvasHeight = window.innerHeight;
    canvas.width = canvasWidth;
    canvas.height = canvasHeight;
    if(!gameState.isPlaying) drawBackground(); // Redraw background if idle
});

// Game State
const gameState = {
    isPlaying: false,
    score: 0,
    speed: 5,
    lastTime: 0,
    animationId: null
};

// Player Object
const player = {
    x: 100,
    y: canvasHeight - 150,
    width: 40,
    height: 80,
    normalHeight: 80,
    slideHeight: 40,
    color: '#e94560',
    velocityY: 0,
    gravity: 0.8,
    jumpPower: -15,
    isJumping: false,
    isSliding: false,

    draw() {
        ctx.fillStyle = this.color;
        // Basic character representation
        ctx.fillRect(this.x, this.y, this.width, this.height);

        // Eye (to show direction)
        ctx.fillStyle = 'white';
        ctx.fillRect(this.x + 25, this.y + (this.isSliding ? 10 : 20), 5, 5);
    },

    update() {
        // Apply gravity
        this.y += this.velocityY;
        this.velocityY += this.gravity;

        // Ground collision
        if (this.y + this.height >= canvasHeight - 50) {
            this.y = canvasHeight - 50 - this.height;
            this.velocityY = 0;
            this.isJumping = false;
        }
    },

    jump() {
        if (!this.isJumping && !this.isSliding) {
            this.velocityY = this.jumpPower;
            this.isJumping = true;
        }
    },

    slide(start) {
        if (start && !this.isJumping) {
            this.isSliding = true;
            this.height = this.slideHeight;
            this.y += (this.normalHeight - this.slideHeight); // Adjust y to stay on ground
        } else if (!start && this.isSliding) {
            this.isSliding = false;
            this.y -= (this.normalHeight - this.slideHeight);
            this.height = this.normalHeight;
        }
    }
};

// Obstacles
let obstacles = [];
const spawnObstacle = () => {
    if (Math.random() < 0.02) {
        // High obstacle (need to slide) or low obstacle (need to jump)
        const isHigh = Math.random() > 0.5;
        obstacles.push({
            x: canvasWidth,
            y: isHigh ? canvasHeight - 130 : canvasHeight - 90,
            width: 30,
            height: isHigh ? 80 : 40,
            color: '#0f3460',
            passed: false
        });
    }
};

// Input Handling
window.addEventListener('keydown', (e) => {
    if (!gameState.isPlaying) return;

    if (e.code === 'Space' || e.code === 'ArrowUp' || e.code === 'KeyW') {
        player.jump();
    }
    if (e.code === 'ArrowDown' || e.code === 'KeyS') {
        player.slide(true);
    }
});

window.addEventListener('keyup', (e) => {
    if (e.code === 'ArrowDown' || e.code === 'KeyS') {
        player.slide(false);
    }
});

// Touch controls for mobile
window.addEventListener('touchstart', (e) => {
    if (!gameState.isPlaying) return;
    const touchY = e.touches[0].clientY;
    if (touchY < window.innerHeight / 2) {
        player.jump();
    } else {
        player.slide(true);
    }
});

window.addEventListener('touchend', () => {
    player.slide(false);
});


// Drawing Functions
const drawBackground = () => {
    // Sky
    ctx.fillStyle = '#1a1a2e';
    ctx.fillRect(0, 0, canvasWidth, canvasHeight);

    // Ground
    ctx.fillStyle = '#16213e';
    ctx.fillRect(0, canvasHeight - 50, canvasWidth, 50);

    // Line separator
    ctx.strokeStyle = '#0f3460';
    ctx.lineWidth = 2;
    ctx.beginPath();
    ctx.moveTo(0, canvasHeight - 50);
    ctx.lineTo(canvasWidth, canvasHeight - 50);
    ctx.stroke();
};

const drawObstacles = () => {
    obstacles.forEach((obs, index) => {
        obs.x -= gameState.speed;

        ctx.fillStyle = obs.color;
        ctx.fillRect(obs.x, obs.y, obs.width, obs.height);

        // Collision Detection
        if (player.x < obs.x + obs.width &&
            player.x + player.width > obs.x &&
            player.y < obs.y + obs.height &&
            player.y + player.height > obs.y) {
            gameOver();
        }

        // Score updating
        if (!obs.passed && obs.x + obs.width < player.x) {
            obs.passed = true;
            gameState.score += 10;
            scoreDisplay.innerText = `Score: ${gameState.score}`;

            // Increase speed slightly
            if (gameState.score % 100 === 0) {
                gameState.speed += 0.5;
            }
        }
    });

    // Remove off-screen obstacles
    obstacles = obstacles.filter(obs => obs.x + obs.width > 0);
};

// Main Game Loop
const gameLoop = (timestamp) => {
    if (!gameState.isPlaying) return;

    ctx.clearRect(0, 0, canvasWidth, canvasHeight);

    drawBackground();
    player.update();
    player.draw();

    spawnObstacle();
    drawObstacles();

    gameState.score += 0.1; // Passive score over time
    scoreDisplay.innerText = `Score: ${Math.floor(gameState.score)}`;

    gameState.animationId = requestAnimationFrame(gameLoop);
};

// Game Flow Controllers
const startGame = () => {
    // Reset State
    player.y = canvasHeight - 150;
    player.velocityY = 0;
    player.isJumping = false;
    player.slide(false);
    obstacles = [];
    gameState.score = 0;
    gameState.speed = 7;
    gameState.isPlaying = true;

    // UI Updates
    mainMenu.classList.add('hidden');
    gameOverMenu.classList.add('hidden');
    gameUI.classList.remove('hidden');

    // Start Loop
    gameState.animationId = requestAnimationFrame(gameLoop);
};

const gameOver = () => {
    gameState.isPlaying = false;
    cancelAnimationFrame(gameState.animationId);

    // UI Updates
    gameUI.classList.add('hidden');
    gameOverMenu.classList.remove('hidden');
    finalScore.innerText = `Final Score: ${Math.floor(gameState.score)}`;
};

// Event Listeners for UI
startBtn.addEventListener('click', startGame);
restartBtn.addEventListener('click', startGame);
menuBtn.addEventListener('click', () => {
    gameOverMenu.classList.add('hidden');
    mainMenu.classList.remove('hidden');
    drawBackground(); // Reset view
});

// Fetch mock auth from Python Backend
const checkAuth = async () => {
    try {
        const response = await fetch('/api/auth');
        const data = await response.json();
        if (data.status === 'success') {
            authStatus.innerText = `Logged in as ${data.user.username} (Level ${data.user.level})`;
        } else {
            authStatus.innerText = 'Guest Mode';
        }
    } catch (e) {
        authStatus.innerText = 'Offline Mode';
        console.warn('Backend not reachable, running offline');
    }
};

// Initialization
drawBackground();
checkAuth();
