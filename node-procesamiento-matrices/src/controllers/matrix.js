const matrixService = require('../services/matrix');

const analyzeMatrices = (req, res) => {
    try {
        const { Q, R } = req.body;

        const validationError = matrixService.validateInput(Q, R);
        if (validationError) {
            console.log(`Error de validación: ${validationError}`);
            return res.status(400).json({
                success: false,
                error: validationError
            });
        }

        console.log(`Analizando matrices - Q: ${Q.length}x${Q[0].length}, R: ${R.length}x${R[0].length}`);

        const analysis = matrixService.analyzeMatrices(Q, R);

        console.log(`Análisis completado - Max: ${analysis.maxValue}, Min: ${analysis.minValue}`);

        res.json({
            success: true,
            data: analysis
        });

    } catch (error) {
        console.error('Error en analyzeMatrices:', error);
        res.status(500).json({
            success: false,
            error: 'Error interno al procesar las matrices',
        });
    }
};

module.exports = {
    analyzeMatrices,
};
