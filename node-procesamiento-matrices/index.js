require('dotenv').config();

const express = require('express');
const cors = require('cors');
const matrixController = require('./src/controllers/matrix');
const authMiddleware = require('./src/middlewares/auth')
const authController = require('./src/controllers/auth')
const app = express();
const PORT = process.env.PORT || 3001;

app.use(express.json());
app.use(cors());

app.post('/auth/login', authController.login);
app.post('/auth/register', authController.register);

app.get('/auth/verify', authMiddleware.verifyToken, authController.verifyToken);
app.post('/analyze', authMiddleware.verifyToken, matrixController.analyzeMatrices);

app.use((req, res) => {
    res.status(404).json({
        success: false,
        error: 'Endpoint no encontrado',
    });
});
app.use((err, req, res, next) => {
    console.error('Error interno no manejado:', err);
    res.status(500).json({
        success: false,
        error: 'Error interno del servidor',
    });
});

app.listen(PORT, () => {
    console.log(`Servidor ejecutándose correctamente en puerto ${PORT}`);
});

module.exports = app;
